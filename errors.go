package reportdeadline

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid report request")
	ErrJobNotFound    = errors.New("report job not found")
	ErrNoQueuedJob    = errors.New("no report job is queued")
	ErrStageFailed    = errors.New("report stage failed")
	ErrInvalidState   = errors.New("invalid report job state")
)
