package proxy

import (
	"sync"
	"time"
)

// limiter admits at most max requests in any rolling window (ADR 0013). A request it refuses is
// not counted, so a refused burst doesn't keep the window full.
type limiter struct {
	mu     sync.Mutex // guards times
	max    int
	window time.Duration
	now    func() time.Time // replaced in tests, so they don't sleep
	times  []time.Time      // when each admitted request in the window arrived, oldest first
}

func newLimiter(max int) *limiter {
	return &limiter{max: max, window: time.Second, now: time.Now}
}

// allow says whether a request arriving now may go on. A nil limiter allows everything.
func (l *limiter) allow() bool {
	if l == nil || l.max <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-l.window)
	keep := 0
	for keep < len(l.times) && !l.times[keep].After(cutoff) {
		keep++
	}
	l.times = l.times[keep:]
	if len(l.times) >= l.max {
		return false
	}
	l.times = append(l.times, now)
	return true
}
