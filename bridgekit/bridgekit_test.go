package bridgekit

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGuardBlocksStalePoll(t *testing.T) {
	g := NewGuard(time.Minute)
	g.Apply(true)
	if g.AcceptPoll(false) {
		t.Fatal("stale poll accepted over pending write")
	}
	if !g.AcceptPoll(true) {
		t.Fatal("confirming poll rejected")
	}
}

func TestWorkerNonBlockingAndFIFO(t *testing.T) {
	w := NewWorker("test", 2, time.Second)
	block := make(chan struct{})
	done := make(chan int, 4)
	w.Enqueue(func(ctx context.Context) error { <-block; done <- 1; return nil })
	w.Enqueue(func(ctx context.Context) error { done <- 2; return errors.New("x") })
	start := time.Now()
	if w.Enqueue(func(ctx context.Context) error { return nil }) {
		// queue may accept if worker already took first job
	}
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("enqueue blocked")
	}
	close(block)
	if got := <-done; got != 1 {
		t.Fatalf("FIFO broken: %d", got)
	}
	if got := <-done; got != 2 {
		t.Fatalf("FIFO broken: %d", got)
	}
}
