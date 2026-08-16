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

func newSubmitTestService(t *testing.T) *Service {
	t.Helper()
	now := time.Unix(100, 0)
	service, err := NewService([]Stage{TemplateStage{}, ParameterStage{}, FooterStage{Text: "done"}}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// assertRejectedNotQueued confirms a rejected request leaves no trace: it is not
// persisted and nothing is enqueued for the scheduler to run.
func assertRejectedNotQueued(t *testing.T, service *Service, request Request) {
	t.Helper()
	if err := service.Submit(context.Background(), request); err != ErrInvalidRequest {
		t.Fatalf("expected ErrInvalidRequest for request %+v, got %v", request, err)
	}
	if _, err := service.Job(context.Background(), request.ID); err != ErrJobNotFound {
		t.Fatalf("rejected job %q should not be persisted, got err=%v", request.ID, err)
	}
	if err := service.RunNext(context.Background()); err != ErrNoQueuedJob {
		t.Fatalf("rejected job %q should not be queued, got err=%v", request.ID, err)
	}
}

func TestSubmitRejectsMissingID(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "", Tenant: "a", Template: "T", Priority: 1, Budget: time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitRejectsWhitespaceOnlyID(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "   ", Tenant: "a", Template: "T", Priority: 1, Budget: time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitRejectsMissingTenant(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "job-1", Tenant: "", Template: "T", Priority: 1, Budget: time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitRejectsWhitespaceOnlyTenant(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "job-1", Tenant: "  ", Template: "T", Priority: 1, Budget: time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitRejectsNegativeBudget(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "job-1", Tenant: "a", Template: "T", Priority: 1, Budget: -time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitRejectsWhenMultipleFieldsInvalid(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "", Tenant: "", Template: "T", Priority: 1, Budget: -time.Second}
	assertRejectedNotQueued(t, service, request)
}

func TestSubmitAcceptsZeroBudget(t *testing.T) {
	service := newSubmitTestService(t)
	request := Request{ID: "job-1", Tenant: "a", Template: "T", Priority: 1, Budget: 0}
	if err := service.Submit(context.Background(), request); err != nil {
		t.Fatalf("zero budget should be accepted, got %v", err)
	}
	if _, err := service.Job(context.Background(), request.ID); err != nil {
		t.Fatalf("accepted job should be persisted, got %v", err)
	}
	if err := service.RunNext(context.Background()); err != nil {
		t.Fatalf("accepted job should run, got %v", err)
	}
	job, err := service.Job(context.Background(), request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != StatusCompleted {
		t.Fatalf("accepted job should complete, got status %s", job.Status)
	}
}

func TestSubmitAcceptsValidRequestAfterRejection(t *testing.T) {
	service := newSubmitTestService(t)
	if err := service.Submit(context.Background(), Request{ID: "", Tenant: "a", Template: "T", Priority: 1, Budget: time.Second}); err != ErrInvalidRequest {
		t.Fatalf("first invalid submit should be rejected, got %v", err)
	}
	valid := Request{ID: "job-1", Tenant: "a", Template: "T", Priority: 1, Budget: time.Second}
	if err := service.Submit(context.Background(), valid); err != nil {
		t.Fatalf("valid submit after a rejection should be accepted, got %v", err)
	}
	if err := service.RunNext(context.Background()); err != nil {
		t.Fatalf("valid job should run after a rejected one, got %v", err)
	}
}
