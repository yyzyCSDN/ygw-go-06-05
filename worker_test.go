package reportdeadline

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// waitingStage models a report stage that has started waiting for data. It
// blocks until its context is cancelled (or the fallback fires) and then
// surfaces the context error, exactly like a stage waiting on an external
// data source that respects cancellation. started is closed once the stage is
// blocked so tests can synchronise before cancelling.
type waitingStage struct {
	started chan struct{}
}

func (waitingStage) Name() string { return "report" }

func (s waitingStage) Run(ctx context.Context, _ Request, document Document) (Document, error) {
	close(s.started)
	select {
	case <-ctx.Done():
		return Document{}, ctx.Err()
	case <-time.After(5 * time.Second):
		return document, nil
	}
}

// TestCancelWhileWaitingForData_PersistsFailed reproduces the reported bug:
// cancelling RunNext while the report stage is waiting for data must leave the
// job and its progress timeline durably in "failed", while the original
// context.Canceled is still returned to the caller and recorded on the job.
func TestCancelWhileWaitingForData_PersistsFailed(t *testing.T) {
	now := time.Unix(100, 0)
	stage := waitingStage{started: make(chan struct{})}
	service, err := NewService([]Stage{TemplateStage{}, stage}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "cancel-wait", Tenant: "acme", Template: "Monthly", Budget: time.Minute}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- service.RunNext(ctx) }()

	// Wait until the report stage is actually waiting for data.
	select {
	case <-stage.started:
	case <-time.After(time.Second):
		t.Fatal("report stage never started waiting for data")
	}

	cancel()

	select {
	case runErr := <-errCh:
		if !errors.Is(runErr, context.Canceled) {
			t.Fatalf("expected RunNext to return context.Canceled, got %v", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("RunNext did not return after cancellation")
	}

	job, err := service.Job(context.Background(), request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusFailed {
		t.Errorf("expected job status %s after cancellation, got %s", StatusFailed, job.Status)
	}
	if !strings.Contains(job.Error, context.Canceled.Error()) {
		t.Errorf("expected job.Error to preserve %q, got %q", context.Canceled.Error(), job.Error)
	}

	events := service.Progress(request.ID)
	want := []JobStatus{StatusQueued, StatusRunning, StatusFailed}
	if len(events) != len(want) {
		t.Fatalf("expected %d progress events, got %d: %+v", len(want), len(events), events)
	}
	for i, event := range events {
		if event.Status != want[i] {
			t.Errorf("progress[%d]: expected %s, got %s", i, want[i], event.Status)
		}
	}
}

// TestBudgetExpiry_PersistsFailed guards the deadline path: when the budget
// elapses while a stage waits for data, the job must still fall to "failed"
// with the deadline error recorded. This already worked because the parent
// context stays alive, and must keep working after the cancellation fix.
func TestBudgetExpiry_PersistsFailed(t *testing.T) {
	now := time.Unix(200, 0)
	stage := waitingStage{started: make(chan struct{})}
	service, err := NewService([]Stage{TemplateStage{}, stage}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "budget-expire", Tenant: "acme", Template: "Monthly", Budget: 20 * time.Millisecond}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- service.RunNext(context.Background()) }()

	select {
	case <-stage.started:
	case <-time.After(time.Second):
		t.Fatal("report stage never started waiting for data")
	}

	select {
	case runErr := <-errCh:
		if !errors.Is(runErr, context.DeadlineExceeded) {
			t.Fatalf("expected RunNext to return context.DeadlineExceeded, got %v", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("RunNext did not return after budget expiry")
	}

	job, err := service.Job(context.Background(), request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusFailed {
		t.Errorf("expected job status %s after budget expiry, got %s", StatusFailed, job.Status)
	}
	if !strings.Contains(job.Error, context.DeadlineExceeded.Error()) {
		t.Errorf("expected job.Error to preserve %q, got %q", context.DeadlineExceeded.Error(), job.Error)
	}
}
