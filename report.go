package reportdeadline

import "time"

type JobStatus string

const (
	StatusQueued    JobStatus = "queued"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

type Request struct {
	ID         string
	Tenant     string
	Template   string
	Parameters map[string]string
	Priority   int
	Budget     time.Duration
}

func (r Request) Clone() Request {
	r.Parameters = cloneMap(r.Parameters)
	return r
}

type Document struct {
	Title    string            `json:"title"`
	Sections []string          `json:"sections"`
	Metadata map[string]string `json:"metadata"`
}

func (d Document) Clone() Document {
	d.Sections = append([]string(nil), d.Sections...)
	d.Metadata = cloneMap(d.Metadata)
	return d
}

type Job struct {
	Request   Request
	Status    JobStatus
	Result    Document
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (j Job) Clone() Job {
	j.Request = j.Request.Clone()
	j.Result = j.Result.Clone()
	return j
}

func cloneMap(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	copy := make(map[string]string, len(source))
	for key, value := range source {
		copy[key] = value
	}
	return copy
}
