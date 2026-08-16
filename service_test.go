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
