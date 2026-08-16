package reportdeadline

import (
	"context"
	"sort"
	"sync"
)

type Repository struct {
	mu   sync.RWMutex
	jobs map[string]Job
}

func NewRepository() *Repository { return &Repository{jobs: make(map[string]Job)} }

func (r *Repository) Save(ctx context.Context, job Job) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[job.Request.ID] = job.Clone()
	return nil
}

func (r *Repository) Get(ctx context.Context, id string) (Job, error) {
	if err := ctx.Err(); err != nil {
		return Job{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	job, exists := r.jobs[id]
	if !exists {
		return Job{}, ErrJobNotFound
	}
	return job.Clone(), nil
}

func (r *Repository) List(ctx context.Context) ([]Job, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	jobs := make([]Job, 0, len(r.jobs))
	for _, job := range r.jobs {
		jobs = append(jobs, job.Clone())
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].CreatedAt.Before(jobs[j].CreatedAt) })
	return jobs, nil
}
