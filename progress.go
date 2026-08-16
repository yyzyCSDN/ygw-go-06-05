package reportdeadline

import (
	"sync"
	"time"
)

type ProgressEvent struct {
	JobID  string
	Status JobStatus
	At     time.Time
}

type ProgressLog struct {
	mu     sync.Mutex
	events []ProgressEvent
}

func (l *ProgressLog) Add(event ProgressEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
}

func (l *ProgressLog) Events(jobID string) []ProgressEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]ProgressEvent, 0)
	for _, event := range l.events {
		if event.JobID == jobID {
			out = append(out, event)
		}
	}
	return out
}
