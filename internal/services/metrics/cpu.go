package metrics

import (
	"context"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// minSampleAge is the shortest period with a meaningful average.
	minSampleAge = 500 * time.Millisecond
	sampleDelay  = 250 * time.Millisecond
	// cpuTimes are user, nice, system, idle, iowait, irq, softirq and steal. The guest times after them are already in user.
	cpuTimes    = 8
	idleTime    = 3
	waitingTime = 4
)

// cpuMeter measures the load between two calls. The admin page asks all the time, so only its first request waits.
type cpuMeter struct {
	root fs.FS

	mutex sync.Mutex
	last  cpuSample
}

// cpuSample holds ticks since the start of the server.
type cpuSample struct {
	idle  float64
	total float64
	at    time.Time
}

// usage returns the average load in percent, or nil when it cannot be measured.
func (m *cpuMeter) usage(ctx context.Context) *float64 {
	previous := m.previous()

	if time.Since(previous.at) < minSampleAge {
		select {
		case <-time.After(sampleDelay):
		case <-ctx.Done():
			return nil
		}
	}

	current := m.takeSample()

	m.mutex.Lock()
	m.last = current
	m.mutex.Unlock()

	total := current.total - previous.total
	if total <= 0 {
		return nil
	}

	busy := total - (current.idle - previous.idle)

	return new(min(max(percent(busy, total), 0), 100))
}

// previous returns the sample of the last call, or a new one when the last is too fresh or does not exist.
func (m *cpuMeter) previous() cpuSample {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if age := time.Since(m.last.at); m.last.at.IsZero() || age < minSampleAge {
		return m.takeSample()
	}

	return m.last
}

func (m *cpuMeter) takeSample() cpuSample {
	sample := cpuSample{at: time.Now()}
	text, _ := fs.ReadFile(m.root, "proc/stat")
	summary, _, _ := strings.Cut(string(text), "\n")

	for i, field := range strings.Fields(strings.TrimPrefix(summary, "cpu")) {
		if i == cpuTimes {
			break
		}

		ticks, _ := strconv.ParseFloat(field, 64)
		sample.total += ticks

		if i == idleTime || i == waitingTime {
			sample.idle += ticks
		}
	}

	return sample
}
