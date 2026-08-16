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
	// Stable sort by descending priority. The comparator must be a strict
	// ordering: ">" keeps equal-priority items in insertion order (FIFO),
	// while ">=" would report both less(i,j) and less(j,i) as true for equal
	// priorities, breaking the strict-weak-ordering contract and letting the
	// stable sort reorder same-priority tasks.
	sort.SliceStable(s.items, func(i, j int) bool { return s.items[i].Priority > s.items[j].Priority })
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
