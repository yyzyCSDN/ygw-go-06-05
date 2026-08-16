package reportdeadline

import (
	"context"
	"testing"
	"time"
)

func TestServiceRunsHighestPriorityFirst(t *testing.T) {
	now := time.Unix(100, 0)
	service, err := NewService([]Stage{TemplateStage{}, ParameterStage{}, FooterStage{Text: "done"}}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	low := Request{ID: "low", Tenant: "a", Template: "Low", Priority: 1, Budget: time.Second}
	high := Request{ID: "high", Tenant: "a", Template: "High", Priority: 10, Budget: time.Second}
	if err := service.Submit(context.Background(), low); err != nil {
		t.Fatal(err)
	}
	if err := service.Submit(context.Background(), high); err != nil {
		t.Fatal(err)
	}
	if err := service.RunNext(context.Background()); err != nil {
		t.Fatal(err)
	}
	job, err := service.Job(context.Background(), high.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusCompleted || job.Result.Title != "High" {
		t.Fatalf("unexpected job: %+v", job)
	}
	if _, ok := service.Cached(high.ID); !ok {
		t.Fatal("completed report was not cached")
	}
}

// TestServiceRunsSamePriorityInFIFOOrder verifies that when two report tasks
// share a priority, the one enqueued first is processed first (stable FIFO).
// This is the integration-level regression for the same-priority ordering
// inversion: second must not overtake first.
func TestServiceRunsSamePriorityInFIFOOrder(t *testing.T) {
	now := time.Unix(100, 0)
	service, err := NewService([]Stage{TemplateStage{}, ParameterStage{}, FooterStage{Text: "done"}}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	first := Request{ID: "first", Tenant: "a", Template: "First", Priority: 5, Budget: time.Second}
	second := Request{ID: "second", Tenant: "a", Template: "Second", Priority: 5, Budget: time.Second}
	if err := service.Submit(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := service.Submit(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	if err := service.RunNext(context.Background()); err != nil {
		t.Fatal(err)
	}
	done, err := service.Job(context.Background(), "first")
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != StatusCompleted || done.Result.Title != "First" {
		t.Fatalf("expected first to complete first, got %+v", done)
	}
	queued, err := service.Job(context.Background(), "second")
	if err != nil {
		t.Fatal(err)
	}
	if queued.Status != StatusQueued {
		t.Fatalf("expected second to remain queued, got %+v", queued)
	}
}
