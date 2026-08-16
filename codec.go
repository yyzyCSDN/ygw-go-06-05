package reportdeadline

import (
	"encoding/json"
	"fmt"
)

func EncodeJob(job Job) ([]byte, error) {
	data, err := json.MarshalIndent(job, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode report job: %w", err)
	}
	return data, nil
}

func DecodeJob(data []byte) (Job, error) {
	var job Job
	if err := json.Unmarshal(data, &job); err != nil {
		return Job{}, fmt.Errorf("decode report job: %w", err)
	}
	if job.Request.ID == "" || job.Request.Tenant == "" {
		return Job{}, ErrInvalidRequest
	}
	return job, nil
}
