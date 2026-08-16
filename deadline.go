package reportdeadline

import (
	"context"
	"time"
)

func WithBudget(parent context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	if budget <= 0 {
		return context.WithTimeout(parent, budget)
	}
	return context.WithTimeout(parent, budget)
}

func Remaining(ctx context.Context, now time.Time) (time.Duration, bool) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0, false
	}
	return deadline.Sub(now), true
}
