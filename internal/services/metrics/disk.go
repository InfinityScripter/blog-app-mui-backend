//go:build !windows

package metrics

import (
	"syscall"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const diskMount = "/"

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
