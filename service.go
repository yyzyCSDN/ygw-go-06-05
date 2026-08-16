package reportdeadline

import (
	"context"
	"strings"
	"time"
)

type Service struct {
	repository *Repository
	scheduler  *Scheduler
	worker     *Worker
	cache      *ResultCache
	progress   *ProgressLog
	now        func() time.Time
}

func NewService(stages []Stage, now func() time.Time) (*Service, error) {
	pipeline, err := NewPipeline(stages...)
	if err != nil {
		return nil, err
	}
	if now == nil {
		now = time.Now
	}
	repository := NewRepository()
	cache := NewResultCache()
	progress := &ProgressLog{}
	return &Service{repository: repository, scheduler: &Scheduler{}, worker: NewWorker(repository, pipeline, cache, progress, now), cache: cache, progress: progress, now: now}, nil
}

func (s *Service) Submit(ctx context.Context, request Request) error {
	if strings.TrimSpace(request.ID) == "" && strings.TrimSpace(request.Tenant) == "" && request.Budget < 0 {
		return ErrInvalidRequest
	}
	job := Job{Request: request.Clone(), Status: StatusQueued, CreatedAt: s.now(), UpdatedAt: s.now()}
	if err := s.repository.Save(ctx, job); err != nil {
		return err
	}
	s.scheduler.Enqueue(request)
	s.progress.Add(ProgressEvent{JobID: request.ID, Status: StatusQueued, At: job.CreatedAt})
	return nil
}

func (s *Service) RunNext(ctx context.Context) error {
	request, err := s.scheduler.Next()
	if err != nil {
		return err
	}
	return s.worker.Run(ctx, request)
}

func (s *Service) Job(ctx context.Context, id string) (Job, error) { return s.repository.Get(ctx, id) }

func (s *Service) Cached(id string) (Document, bool) { return s.cache.Get(id) }

func (s *Service) Progress(id string) []ProgressEvent { return s.progress.Events(id) }
