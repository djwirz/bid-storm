package proxy

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLimiterRollingWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(25)
	l.now = func() time.Time { return now }
	for i := range 25 {
		if !l.allow() {
			t.Fatalf("request %d refused", i)
		}
	}
	if l.allow() {
		t.Fatal("the 26th request in a second was allowed")
	}
	// Refused requests don't count: 999 ms later the first 25 are still in the window, and a
	// refused burst has not extended it.
	now = now.Add(999 * time.Millisecond)
	if l.allow() {
		t.Fatal("allowed inside the window")
	}
	now = now.Add(time.Millisecond) // the first 25 are now a full second old
	for i := range 25 {
		if !l.allow() {
			t.Fatalf("request %d refused after the window passed", i)
		}
	}
	if l.allow() {
		t.Fatal("over the limit again")
	}
}

func TestLimiterIsRolling(t *testing.T) {
	now := time.Unix(1000, 0)
	l := newLimiter(2)
	l.now = func() time.Time { return now }
	l.allow() // t=0
	now = now.Add(600 * time.Millisecond)
	l.allow() // t=0.6
	now = now.Add(600 * time.Millisecond)
	// t=1.2: the first has left the window, the second hasn't, so one more fits and no more.
	if !l.allow() || l.allow() {
		t.Fatal("not a rolling window")
	}
}

func TestLimiterOffAndNil(t *testing.T) {
	var none *limiter
	zero := newLimiter(0)
	for range 1000 {
		if !none.allow() || !zero.allow() {
			t.Fatal("a limiter that is off refused")
		}
	}
}

func TestLimiterConcurrentCallersNeverExceedTheLimit(t *testing.T) {
	l := newLimiter(25)
	l.now = func() time.Time { return time.Unix(1000, 0) } // one instant: only 25 may pass
	var admitted atomic.Int64
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if l.allow() {
				admitted.Add(1)
			}
		})
	}
	wg.Wait()
	if n := admitted.Load(); n != 25 {
		t.Fatalf("%d admitted, want 25", n)
	}
}
