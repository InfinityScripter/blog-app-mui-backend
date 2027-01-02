package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
)

// sweepEvery is how many requests pass between two cleanups of old counters.
const sweepEvery = 500

// forceLimitHeader switches the limiter on for one test request. The service reads it only when limits are off.
const forceLimitHeader = "X-Test-Rate-Limit"

type counter struct {
	requests int
	resetAt  time.Time
}

// limiter counts requests in fixed windows. Counters live in memory: the service runs as one process.
type limiter struct {
	mutex    sync.Mutex
	counters map[string]counter
	requests int
}

func newLimiter() *limiter {
	return &limiter{counters: make(map[string]counter)}
}

// take counts a request. It returns how long to wait when the limit is reached.
func (l *limiter) take(key string, limit int, window time.Duration) (wait time.Duration, ok bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	now := time.Now()
	l.sweep(now)

	current, found := l.counters[key]
	if !found || !now.Before(current.resetAt) {
		l.counters[key] = counter{requests: 1, resetAt: now.Add(window)}

		return 0, true
	}

	if current.requests >= limit {
		return current.resetAt.Sub(now), false
	}

	current.requests++
	l.counters[key] = current

	return 0, true
}

func (l *limiter) sweep(now time.Time) {
	l.requests++

	if l.requests < sweepEvery {
		return
	}

	l.requests = 0

	for key, item := range l.counters {
		if !now.Before(item.resetAt) {
			delete(l.counters, key)
		}
	}
}

func (p *Protector) limit(w http.ResponseWriter, r *http.Request, rule *RateLimit) error {
	if rule == nil || !p.options.RateLimitsEnabled && r.Header.Get(forceLimitHeader) == "" {
		return nil
	}

	ip := TrustedIP(r, p.options.TrustedProxyHops)

	wait, ok := p.limiter.take(rule.Name+":"+ip, rule.Requests, rule.window)
	if ok {
		return nil
	}

	w.Header().Set("Retry-After", strconv.Itoa(max(1, int(math.Ceil(wait.Seconds())))))

	return apperr.New(http.StatusTooManyRequests, apperr.MessageTooManyRequests)
}
