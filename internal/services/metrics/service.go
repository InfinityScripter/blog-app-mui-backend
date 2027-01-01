// Package metrics measures the server for the admin page. It reads the files of Linux. On another system
// most of the numbers are empty, and the page still opens.
package metrics

import (
	"context"
	"io/fs"
	"math"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	metricsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/metrics"
)

const (
	diskMount     = "/"
	bytesInKB     = 1024
	loadAverages  = 3
	statmResident = 1
)

// distroName finds the name for people in /etc/os-release.
var distroName = regexp.MustCompile(`(?m)^PRETTY_NAME="?([^"\n]+)"?$`)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service measures the server.
type Service interface {
	// Collect never fails: a source that does not answer leaves its fields empty.
	Collect(ctx context.Context) entities.SystemMetrics
}

type service struct {
	repository metricsrepo.Repository
	root       fs.FS
	logger     *zap.Logger
	startedAt  time.Time
	cpu        *cpuMeter
}

// New creates the service. root is the file system of the server with /proc and /etc.
func New(repository metricsrepo.Repository, root fs.FS, logger *zap.Logger) Service {
	return &service{repository: repository, root: root, logger: logger, startedAt: time.Now(), cpu: &cpuMeter{root: root}}
}

func (s *service) Collect(ctx context.Context) entities.SystemMetrics {
	return entities.SystemMetrics{
		Host: s.host(),
		CPU: entities.CPUMetrics{
			Cores:        runtime.NumCPU(),
			LoadAvg:      s.loadAverage(),
			UsagePercent: s.cpu.usage(ctx),
		},
		Memory:   s.memory(),
		Disk:     s.disk(),
		Process:  s.process(),
		Database: s.database(ctx),
	}
}

func (s *service) host() entities.HostMetrics {
	hostname, err := os.Hostname()
	if err != nil {
		s.logger.Warn("Cannot read the name of the host", zap.Error(err))
	}

	host := entities.HostMetrics{
		Hostname:      hostname,
		Platform:      runtime.GOOS,
		Kernel:        strings.TrimSpace(s.read("proc/sys/kernel/osrelease")),
		UptimeSeconds: int64(math.Round(number(s.fields("proc/uptime"), 0))),
		Timestamp:     time.Now(),
	}

	if match := distroName.FindStringSubmatch(s.read("etc/os-release")); match != nil {
		host.Distro = &match[1]
	}

	return host
}

func (s *service) loadAverage() []float64 {
	fields := s.fields("proc/loadavg")
	averages := make([]float64, loadAverages)

	for i := range averages {
		averages[i] = round(number(fields, i))
	}

	return averages
}

func (s *service) memory() entities.MemoryMetrics {
	values := s.memoryInfo()
	// MemAvailable counts the page cache that the kernel can drop, MemFree does not.
	total, available := values["MemTotal"], values["MemAvailable"]

	memory := entities.MemoryMetrics{
		TotalBytes:     total,
		UsedBytes:      total - available,
		AvailableBytes: available,
		UsedPercent:    percent(total-available, total),
	}

	if swap := values["SwapTotal"]; swap > 0 {
		used := swap - values["SwapFree"]
		memory.Swap = &entities.SwapMetrics{TotalBytes: swap, UsedBytes: used, UsedPercent: percent(used, swap)}
	}

	return memory
}

// memoryInfo reads lines like "MemTotal: 2048 kB" into bytes.
func (s *service) memoryInfo() map[string]int64 {
	values := make(map[string]int64)

	for line := range strings.Lines(s.read("proc/meminfo")) {
		name, value, _ := strings.Cut(line, ":")
		values[name] = int64(number(strings.Fields(value), 0)) * bytesInKB
	}

	return values
}

func (s *service) disk() *entities.DiskMetrics {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(diskMount, &stat); err != nil {
		s.logger.Warn("Cannot measure the disk", zap.Error(err))

		return nil
	}

	// The fields have different integer types on different systems. A float64 is exact up to 9 petabytes.
	blockSize := float64(stat.Bsize)
	used := float64(stat.Blocks-stat.Bfree) * blockSize
	available := float64(stat.Bavail) * blockSize

	disk := &entities.DiskMetrics{
		Mount:          diskMount,
		TotalBytes:     int64(float64(stat.Blocks) * blockSize),
		UsedBytes:      int64(used),
		AvailableBytes: int64(available),
		UsedPercent:    percent(used, used+available),
	}

	if stat.Files > 0 {
		disk.InodesUsedPercent = new(percent(stat.Files-stat.Ffree, stat.Files))
	}

	return disk
}

func (s *service) process() entities.ProcessMetrics {
	var memory runtime.MemStats

	runtime.ReadMemStats(&memory)

	return entities.ProcessMetrics{
		PID:            os.Getpid(),
		RuntimeVersion: runtime.Version(),
		UptimeSeconds:  int64(math.Round(time.Since(s.startedAt).Seconds())),
		RSSBytes:       int64(number(s.fields("proc/self/statm"), statmResident)) * int64(os.Getpagesize()),
		HeapUsedBytes:  memory.HeapAlloc,
		HeapTotalBytes: memory.HeapSys - memory.HeapReleased,
	}
}

func (s *service) database(ctx context.Context) entities.DatabaseMetrics {
	metrics, err := s.repository.GetDatabaseMetrics(ctx)
	if err != nil {
		s.logger.Warn("Cannot measure the database", zap.Error(err))
	}

	return metrics
}

func (s *service) read(name string) string {
	text, err := fs.ReadFile(s.root, name)
	if err != nil {
		s.logger.Debug("Cannot read a file with metrics", zap.Error(err))
	}

	return string(text)
}

func (s *service) fields(name string) []string {
	return strings.Fields(s.read(name))
}

// number returns the field as a number, or zero when it is missing.
func number(fields []string, index int) float64 {
	if index >= len(fields) {
		return 0
	}

	value, _ := strconv.ParseFloat(fields[index], 64)

	return value
}

// percent keeps one digit after the point.
func percent[T int64 | uint64 | float64](part, whole T) float64 {
	if whole <= 0 {
		return 0
	}

	return round(float64(part) / float64(whole) * 100)
}

func round(value float64) float64 {
	return math.Round(value*10) / 10
}
