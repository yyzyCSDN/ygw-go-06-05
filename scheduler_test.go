package reportdeadline

import (
	"fmt"
	"sync"
	"testing"
)

func TestSchedulerPreservesFIFOForEqualPriorities(t *testing.T) {
	scheduler := &Scheduler{}
	scheduler.Enqueue(Request{ID: "first", Priority: 5})
	scheduler.Enqueue(Request{ID: "second", Priority: 5})

	for _, want := range []string{"first", "second"} {
		request, err := scheduler.Next()
		if err != nil {
			t.Fatal(err)
		}
		if request.ID != want {
			t.Fatalf("got %q, want %q", request.ID, want)
		}
	}
}

func TestSchedulerOrdersConcurrentEnqueuesByPriority(t *testing.T) {
	const count = 32
	scheduler := &Scheduler{}
	var wait sync.WaitGroup
	wait.Add(count)
	for priority := 0; priority < count; priority++ {
		priority := priority
		go func() {
			defer wait.Done()
			scheduler.Enqueue(Request{ID: fmt.Sprintf("job-%d", priority), Priority: priority})
		}()
	}
	wait.Wait()

	for wantPriority := count - 1; wantPriority >= 0; wantPriority-- {
		request, err := scheduler.Next()
		if err != nil {
			t.Fatal(err)
		}
		if request.Priority != wantPriority {
			t.Fatalf("got priority %d, want %d", request.Priority, wantPriority)
		}
	}
}
