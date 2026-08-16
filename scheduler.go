package reportdeadline

import (
	"sort"
	"sync"
)

type Scheduler struct {
	mu    sync.Mutex
	items []Request
}

func (s *Scheduler) Enqueue(request Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, request.Clone())
	sort.SliceStable(s.items, func(i, j int) bool { return s.items[i].Priority >= s.items[j].Priority })
}

func (s *Scheduler) Next() (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.items) == 0 {
		return Request{}, ErrNoQueuedJob
	}
	request := s.items[0].Clone()
	s.items = append([]Request(nil), s.items[1:]...)
	return request, nil
}

func (s *Scheduler) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.items)
}
