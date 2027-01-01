// Package metrics answers requests about the load of the server.
package metrics

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/systemmetrics"
	metricsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/metrics"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// AdminSystemMetricsGetHandler shows the load of the server.
type AdminSystemMetricsGetHandler struct {
	metricsService metricsservice.Service
}

// NewAdminSystemMetricsGetHandler creates the handler.
func NewAdminSystemMetricsGetHandler(metricsService metricsservice.Service) *AdminSystemMetricsGetHandler {
	return &AdminSystemMetricsGetHandler{metricsService: metricsService}
}

// Process handles GET /api/admin/system-metrics.
func (h *AdminSystemMetricsGetHandler) Process(
	ctx context.Context,
	_ api.AdminSystemMetricsGetRequestObject,
) (api.AdminSystemMetricsGetResponseObject, error) {
	metrics := h.metricsService.Collect(ctx)

	return api.AdminSystemMetricsGet200JSONResponse{
		Success: true,
		Data: api.SystemMetrics{
			Host: api.HostMetrics{
				Hostname:      metrics.Host.Hostname,
				Platform:      metrics.Host.Platform,
				Kernel:        metrics.Host.Kernel,
				Distro:        metrics.Host.Distro,
				UptimeSeconds: metrics.Host.UptimeSeconds,
				Timestamp:     timestamp.New(metrics.Host.Timestamp),
			},
			Cpu:      api.CpuMetrics(metrics.CPU),
			Memory:   convertMemory(metrics.Memory),
			Disk:     (*api.DiskMetrics)(metrics.Disk),
			Process:  convertProcess(metrics.Process),
			Database: api.DatabaseMetrics(metrics.Database),
		},
	}, nil
}

func convertMemory(memory entities.MemoryMetrics) api.MemoryMetrics {
	return api.MemoryMetrics{
		TotalBytes:     memory.TotalBytes,
		UsedBytes:      memory.UsedBytes,
		AvailableBytes: memory.AvailableBytes,
		UsedPercent:    memory.UsedPercent,
		Swap:           (*api.SwapMetrics)(memory.Swap),
	}
}

func convertProcess(process entities.ProcessMetrics) api.ProcessMetrics {
	return api.ProcessMetrics{
		Pid:            process.PID,
		NodeVersion:    process.RuntimeVersion,
		UptimeSeconds:  process.UptimeSeconds,
		RssBytes:       process.RSSBytes,
		HeapUsedBytes:  process.HeapUsedBytes,
		HeapTotalBytes: process.HeapTotalBytes,
	}
}
