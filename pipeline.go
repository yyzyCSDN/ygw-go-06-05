package reportdeadline

import (
	"context"
	"fmt"
)

type Pipeline struct {
	stages []Stage
}

func NewPipeline(stages ...Stage) (*Pipeline, error) {
	if len(stages) == 0 {
		return nil, ErrStageFailed
	}
	for _, stage := range stages {
		if stage == nil {
			return nil, ErrStageFailed
		}
	}
	return &Pipeline{stages: append([]Stage(nil), stages...)}, nil
}

func (p *Pipeline) Run(ctx context.Context, request Request) (Document, error) {
	document := Document{}
	for _, stage := range p.stages {
		if err := ctx.Err(); err != nil {
			return Document{}, err
		}
		next, err := stage.Run(ctx, request.Clone(), document.Clone())
		if err != nil {
			return Document{}, fmt.Errorf("%w: %s: %w", ErrStageFailed, stage.Name(), err)
		}
		document = next
	}
	return document, nil
}
