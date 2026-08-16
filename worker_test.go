package reportdeadline

import (
	"context"
	"errors"
	"testing"
	"time"
)

type failingRenderStage struct{}

func (failingRenderStage) Name() string { return "render" }

func (failingRenderStage) Run(context.Context, Request, Document) (Document, error) {
	return Document{}, errors.New("render failed")
}

func TestFailedPipelineEndsProgressAsFailed(t *testing.T) {
	service, err := NewService([]Stage{failingRenderStage{}}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "failed-report", Tenant: "acme", Budget: time.Second}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if err := service.RunNext(context.Background()); err == nil {
		t.Fatal("RunNext succeeded, want stage failure")
	}

	events := service.Progress(request.ID)
	if got := events[len(events)-1].Status; got != StatusFailed {
		t.Fatalf("last progress status = %q, want %q; events: %+v", got, StatusFailed, events)
	}
	for i, event := range events {
		if event.Status == StatusCompleted {
			t.Fatalf("unexpected completed progress at index %d: %+v", i, events)
		}
	}
}
