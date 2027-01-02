package entities

import (
	"time"
)

// SystemMetrics is the load of the server at one moment. Disk is nil when the file system does not answer.
type SystemMetrics struct {
	Host     HostMetrics
	CPU      CPUMetrics
	Memory   MemoryMetrics
	Disk     *DiskMetrics
	Process  ProcessMetrics
	Database DatabaseMetrics
}

// HostMetrics describes the server.
type HostMetrics struct {
	Hostname      string
	Platform      string
	Kernel        string
	Distro        *string
	UptimeSeconds int64
	Timestamp     time.Time
}

// CPUMetrics is the load of the processors. LoadAvg is for 1, 5 and 15 minutes.
type CPUMetrics struct {
	Cores        int
	LoadAvg      []float64
	UsagePercent *float64
}

// MemoryMetrics is the memory of the server. Swap is nil when there is none.
type MemoryMetrics struct {
	AvailableBytes int64
	Swap           *SwapMetrics
	TotalBytes     int64
	UsedBytes      int64
	UsedPercent    float64
}

// SwapMetrics is the swap of the server.
type SwapMetrics struct {
	TotalBytes  int64
	UsedBytes   int64
	UsedPercent float64
}

// DiskMetrics is one file system. InodesUsedPercent is nil when it does not count inodes.
type DiskMetrics struct {
	AvailableBytes    int64
	InodesUsedPercent *float64
	Mount             string
	TotalBytes        int64
	UsedBytes         int64
	UsedPercent       float64
}

// ProcessMetrics describes this process.
type ProcessMetrics struct {
	PID            int
	RuntimeVersion string
	UptimeSeconds  int64
	RSSBytes       int64
	HeapUsedBytes  uint64
	HeapTotalBytes uint64
}

// DatabaseMetrics describes the database of the blog. Fields are nil when it does not answer.
type DatabaseMetrics struct {
	ActiveConnections *int64 `db:"active_connections"`
	SizeBytes         *int64 `db:"size_bytes"`
}
