package metrics

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/metrics/mocks"
)

func file(text string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(text)}
}

func TestService_Collect(t *testing.T) {
	// arrange
	repository := mocks.NewMockRepository(gomock.NewController(t))
	repository.EXPECT().GetDatabaseMetrics(gomock.Any()).Return(entities.DatabaseMetrics{SizeBytes: new(int64(7))}, nil)

	service := New(repository, fstest.MapFS{
		"proc/uptime":               file("1234.56 999.00\n"),
		"proc/loadavg":              file("0.14 1.25 10.06 2/345 6789\n"),
		"proc/sys/kernel/osrelease": file("6.8.0-86-generic\n"),
		"proc/meminfo": file(
			"MemTotal: 4000 kB\nMemFree: 10 kB\nMemAvailable: 1000 kB\nSwapTotal: 300 kB\nSwapFree: 200 kB\n",
		),
		"etc/os-release": file("NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\nID=ubuntu\n"),
	}, zap.NewNop())

	// act
	metrics := service.Collect(t.Context())

	// assert
	require.Equal(t, int64(1235), metrics.Host.UptimeSeconds)
	require.Equal(t, "6.8.0-86-generic", metrics.Host.Kernel)
	require.Equal(t, new("Ubuntu 24.04 LTS"), metrics.Host.Distro)
	require.Equal(t, []float64{0.1, 1.3, 10.1}, metrics.CPU.LoadAvg)
	require.Equal(t, entities.MemoryMetrics{
		TotalBytes:     4000 * 1024,
		UsedBytes:      3000 * 1024,
		AvailableBytes: 1000 * 1024,
		UsedPercent:    75,
		Swap:           &entities.SwapMetrics{TotalBytes: 300 * 1024, UsedBytes: 100 * 1024, UsedPercent: 33.3},
	}, metrics.Memory)
	require.Equal(t, entities.DatabaseMetrics{SizeBytes: new(int64(7))}, metrics.Database)
}

func TestService_CollectWithoutSources(t *testing.T) {
	repository := mocks.NewMockRepository(gomock.NewController(t))
	repository.EXPECT().GetDatabaseMetrics(gomock.Any()).Return(entities.DatabaseMetrics{}, errors.New("no connection"))

	metrics := New(repository, fstest.MapFS{}, zap.NewNop()).Collect(t.Context())

	require.Nil(t, metrics.Host.Distro)
	require.Nil(t, metrics.CPU.UsagePercent)
	require.Equal(t, []float64{0, 0, 0}, metrics.CPU.LoadAvg)
	require.Equal(t, entities.MemoryMetrics{}, metrics.Memory)
	require.Equal(t, entities.DatabaseMetrics{}, metrics.Database)
}

// cpuSamples is a file system where every read of /proc/stat gives the next text.
type cpuSamples []string

func (s *cpuSamples) Open(name string) (fs.File, error) {
	text := (*s)[0]
	*s = (*s)[1:]

	return fstest.MapFS{name: file(text)}.Open(name)
}

func TestCPUMeter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		meter := &cpuMeter{root: &cpuSamples{
			"cpu  100 0 50 800 50 0 0 0 30 0\ncpu0 1 1 1 1\n",
			"cpu  120 0 60 860 60 0 0 0 30 0\n",
			"cpu  150 0 80 900 60 2 3 5 30 0\n",
			"cpu  150 0 80 900 60 2 3 5 30 0\n",
		}}

		// The first request waits for a second sample.
		start := time.Now()

		require.Equal(t, new(30.0), meter.usage(t.Context()))
		require.Equal(t, sampleDelay, time.Since(start))

		// The next one compares with the last sample and answers at once.
		time.Sleep(minSampleAge)

		start = time.Now()

		require.Equal(t, new(60.0), meter.usage(t.Context()))
		require.Zero(t, time.Since(start))

		// The client left during the wait.
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		require.Nil(t, meter.usage(ctx))
	})
}
