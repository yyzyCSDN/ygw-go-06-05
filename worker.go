package reportdeadline

import (
	"context"
	"time"
)

type Worker struct {
	repository *Repository
	pipeline   *Pipeline
	cache      *ResultCache
	progress   *ProgressLog
	now        func() time.Time
}

func NewWorker(repository *Repository, pipeline *Pipeline, cache *ResultCache, progress *ProgressLog, now func() time.Time) *Worker {
	if now == nil {
		now = time.Now
	}
	return &Worker{repository: repository, pipeline: pipeline, cache: cache, progress: progress, now: now}
}

func (w *Worker) Run(ctx context.Context, request Request) error {
	job, err := w.repository.Get(ctx, request.ID)
	if err != nil {
		return err
	}
	if job.Status != StatusQueued {
		return ErrInvalidState
	}
	job.Status = StatusRunning
	job.UpdatedAt = w.now()
	if err := w.repository.Save(ctx, job); err != nil {
		return err
	}
	w.progress.Add(ProgressEvent{JobID: request.ID, Status: StatusRunning, At: job.UpdatedAt})
	jobCtx, cancel := WithBudget(ctx, request.Budget)
	defer cancel()
	document, runErr := w.pipeline.Run(jobCtx, request)
	job.UpdatedAt = w.now()
	if runErr != nil {
		job.Status = StatusFailed
		job.Error = runErr.Error()
		// Persist the terminal failure with a fresh context. The run usually
		// ends here precisely because the caller cancelled ctx, and
		// Repository.Save refuses to write once ctx.Err() is set — using that
		// same cancelled ctx would silently drop the failure and leave the job
		// stuck in "running" forever. runErr (wrapping the original
		// context.Canceled) is still returned to the caller unchanged.
		_ = w.repository.Save(context.Background(), job)
		w.progress.Add(ProgressEvent{JobID: request.ID, Status: StatusFailed, At: job.UpdatedAt})
		return runErr
	}
	job.Status = StatusCompleted
	job.Result = document.Clone()
	if err := w.repository.Save(ctx, job); err != nil {
		return err
	}
	w.cache.Put(request.ID, document)
	w.progress.Add(ProgressEvent{JobID: request.ID, Status: StatusCompleted, At: job.UpdatedAt})
	return nil
}
