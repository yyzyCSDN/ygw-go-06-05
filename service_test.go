package reportdeadline

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSubmitValidatesEachRequiredField(t *testing.T) {
	tests := []struct {
		name    string
		request Request
	}{
		{
			name:    "missing job ID",
			request: Request{Tenant: "acme", Template: "Monthly", Budget: time.Second},
		},
		{
			name:    "missing tenant",
			request: Request{ID: "monthly", Template: "Monthly", Budget: time.Second},
		},
		{
			name:    "negative budget",
			request: Request{ID: "monthly", Tenant: "acme", Template: "Monthly", Budget: -time.Second},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, err := NewService([]Stage{TemplateStage{}}, time.Now)
			if err != nil {
				t.Fatal(err)
			}
			if err := service.Submit(context.Background(), test.request); !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("Submit() error = %v, want %v", err, ErrInvalidRequest)
			}
			if got := service.scheduler.Len(); got != 0 {
				t.Fatalf("queued invalid requests = %d, want 0", got)
			}
		})
	}
}

func TestSubmitAcceptsValidRequest(t *testing.T) {
	service, err := NewService([]Stage{TemplateStage{}}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "monthly", Tenant: "acme", Template: "Monthly", Budget: time.Second}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatalf("Submit() error = %v, want nil", err)
	}
	if got := service.scheduler.Len(); got != 1 {
		t.Fatalf("queued valid requests = %d, want 1", got)
	}
	job, err := service.Job(context.Background(), request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusQueued {
		t.Fatalf("job status = %q, want %q", job.Status, StatusQueued)
	}
}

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
