// Package bridgekit provides the shared async, non-blocking primitives
// every Nemo bridge uses so HomeKit handlers never wait on upstream
// devices or cloud services.
package bridgekit

import (
	"context"
	"log"
	"sync"
	"time"
)

// Guard protects a pending optimistic write from stale poll snapshots.
type Guard struct {
	mu      sync.Mutex
	pending *interface{}
	until   time.Time
	grace   time.Duration
}

func NewGuard(grace time.Duration) *Guard { return &Guard{grace: grace} }

// Apply records an optimistic user write.
func (g *Guard) Apply(v interface{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.pending = &v
	g.until = time.Now().Add(g.grace)
}

// Confirm marks upstream confirmation; guard holds for the grace period.
func (g *Guard) Confirm() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.until = time.Now().Add(g.grace)
}

// AcceptPoll reports whether a poll snapshot may overwrite state.
// Snapshots equal to the pending value are always accepted.
func (g *Guard) AcceptPoll(v interface{}) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.pending == nil || time.Now().After(g.until) {
		g.pending = nil
		return true
	}
	return *g.pending == v
}

// Worker runs confirmation jobs FIFO on its own goroutine. Enqueue
// never blocks the caller; a full queue drops with a log line rather
// than stalling HomeKit.
type Worker struct {
	jobs    chan func(context.Context) error
	timeout time.Duration
	name    string
}

func NewWorker(name string, queue int, timeout time.Duration) *Worker {
	w := &Worker{jobs: make(chan func(context.Context) error, queue), timeout: timeout, name: name}
	go w.loop()
	return w
}

func (w *Worker) loop() {
	for job := range w.jobs {
		ctx, cancel := context.WithTimeout(context.Background(), w.timeout)
		start := time.Now()
		if err := job(ctx); err != nil {
			log.Printf("%s: confirm failed after %s: %v", w.name, time.Since(start), err)
		} else {
			log.Printf("%s: confirm ok in %s", w.name, time.Since(start))
		}
		cancel()
	}
}

// Enqueue is non-blocking.
func (w *Worker) Enqueue(job func(context.Context) error) bool {
	select {
	case w.jobs <- job:
		return true
	default:
		log.Printf("%s: confirm queue full, dropping job", w.name)
		return false
	}
}

// RefreshLoop calls fn on a ticker in its own goroutine with a bounded
// context; slow or dead upstream never blocks callers.
func RefreshLoop(name string, every, timeout time.Duration, fn func(context.Context) error) {
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for range t.C {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			start := time.Now()
			if err := fn(ctx); err != nil {
				log.Printf("%s: refresh failed after %s: %v", name, time.Since(start), err)
			}
			cancel()
		}
	}()
}
