package reportdeadline

import (
	"fmt"
	"sync"
	"testing"
)

// TestSchedulerSamePriorityFIFO verifies that tasks sharing a priority are
// dequeued in the order they were enqueued (first-in, first-out). This is the
// regression for the ordering inversion: enqueueing first then second used to
// return second first.
func TestSchedulerSamePriorityFIFO(t *testing.T) {
	s := &Scheduler{}
	requests := []Request{
		{ID: "first", Tenant: "a", Priority: 5},
		{ID: "second", Tenant: "a", Priority: 5},
		{ID: "third", Tenant: "a", Priority: 5},
	}
	for _, r := range requests {
		s.Enqueue(r)
	}
	for _, want := range requests {
		got, err := s.Next()
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if got.ID != want.ID {
			t.Fatalf("expected %s, got %s", want.ID, got.ID)
		}
	}
	if _, err := s.Next(); err != ErrNoQueuedJob {
		t.Fatalf("expected ErrNoQueuedJob after draining, got %v", err)
	}
}

// TestSchedulerHigherPriorityFirst verifies that a higher-priority task
// enqueued after a lower-priority one is still dequeued first, while equal
// priorities keep their insertion order. Guards against regressing the
// different-priority path while fixing FIFO.
func TestSchedulerHigherPriorityFirst(t *testing.T) {
	s := &Scheduler{}
	s.Enqueue(Request{ID: "low-1", Tenant: "a", Priority: 1})
	s.Enqueue(Request{ID: "high-1", Tenant: "a", Priority: 9})
	s.Enqueue(Request{ID: "high-2", Tenant: "a", Priority: 9})
	s.Enqueue(Request{ID: "low-2", Tenant: "a", Priority: 1})

	want := []string{"high-1", "high-2", "low-1", "low-2"}
	for _, id := range want {
		got, err := s.Next()
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if got.ID != id {
			t.Fatalf("expected %s, got %s", id, got.ID)
		}
	}
}

// TestSchedulerInterleavedEnqueueNext verifies that FIFO within a priority is
// preserved when enqueue and dequeue are interleaved over time, not only when
// everything is enqueued up front.
func TestSchedulerInterleavedEnqueueNext(t *testing.T) {
	s := &Scheduler{}
	s.Enqueue(Request{ID: "a1", Tenant: "a", Priority: 3})
	s.Enqueue(Request{ID: "a2", Tenant: "a", Priority: 3})

	if got, _ := s.Next(); got.ID != "a1" {
		t.Fatalf("expected a1, got %s", got.ID)
	}
	// A new same-priority item must land after the still-queued a2, not jump it.
	s.Enqueue(Request{ID: "a3", Tenant: "a", Priority: 3})

	if got, _ := s.Next(); got.ID != "a2" {
		t.Fatalf("expected a2, got %s", got.ID)
	}
	if got, _ := s.Next(); got.ID != "a3" {
		t.Fatalf("expected a3, got %s", got.ID)
	}
}

// TestSchedulerConcurrentEnqueueOrdering verifies that under concurrent
// enqueues the scheduler neither loses nor duplicates items, keeps higher
// priority ahead of lower priority, and preserves the relative insertion order
// of each producer's same-priority items. Guards the concurrent-enqueue path.
func TestSchedulerConcurrentEnqueueOrdering(t *testing.T) {
	s := &Scheduler{}

	const producers = 8 // 4 high-priority + 4 low-priority
	const perProducer = 40
	const highPriority, lowPriority = 9, 1

	var wg sync.WaitGroup
	for p := 0; p < producers; p++ {
		priority := lowPriority
		if p%2 == 0 {
			priority = highPriority
		}
		wg.Add(1)
		go func(p, priority int) {
			defer wg.Done()
			for i := 0; i < perProducer; i++ {
				s.Enqueue(Request{ID: fmt.Sprintf("p%d-%d", p, i), Tenant: "a", Priority: priority})
			}
		}(p, priority)
	}
	wg.Wait()

	total := producers * perProducer
	seen := make(map[string]bool, total)
	nextIndex := make(map[int]int, producers)
	sawLow := false

	for s.Len() > 0 {
		got, err := s.Next()
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if seen[got.ID] {
			t.Fatalf("duplicate item dequeued: %s", got.ID)
		}
		seen[got.ID] = true

		var p, i int
		if _, err := fmt.Sscanf(got.ID, "p%d-%d", &p, &i); err != nil {
			t.Fatalf("unexpected id format: %s", got.ID)
		}
		// Each producer enqueues its own items sequentially, so within a
		// priority the items must be dequeued in the producer's index order.
		if i != nextIndex[p] {
			t.Fatalf("producer %d: expected index %d, got %d (id %s)", p, nextIndex[p], i, got.ID)
		}
		nextIndex[p] = i + 1

		// Priority boundary: once a low-priority item appears, no
		// high-priority item may follow.
		if got.Priority == lowPriority {
			sawLow = true
		} else if got.Priority == highPriority && sawLow {
			t.Fatalf("high-priority item %s dequeued after a low-priority item", got.ID)
		}
	}

	if len(seen) != total {
		t.Fatalf("expected %d items, got %d", total, len(seen))
	}
}
