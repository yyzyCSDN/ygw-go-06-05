package reportdeadline

import (
	"context"
	"errors"
	"testing"
	"time"
)

type cancelAwareStage struct {
	started chan struct{}
}

func (s cancelAwareStage) Name() string { return "cancel-aware" }

func (s cancelAwareStage) Run(ctx context.Context, _ Request, document Document) (Document, error) {
	close(s.started)
	<-ctx.Done()
	return document, ctx.Err()
}

func TestWorkerPersistsFailureAfterCallerCancellation(t *testing.T) {
	stage := cancelAwareStage{started: make(chan struct{})}
	service, err := NewService([]Stage{stage}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "cancelled-report", Tenant: "acme", Budget: time.Second}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- service.RunNext(ctx) }()
	<-stage.started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("RunNext error = %v, want context.Canceled", err)
	}

	job, err := service.Job(context.Background(), request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusFailed || job.Error == "" {
		t.Fatalf("job was not persisted as failed: %+v", job)
	}
	events := service.Progress(request.ID)
	if got := events[len(events)-1].Status; got != StatusFailed {
		t.Fatalf("last progress status = %q, want %q", got, StatusFailed)
	}
}
