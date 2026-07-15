package coreweave

import (
	"context"
	"time"
)

// PollTimeout returns the duration to pass to a single PollUntil call within an
// overall CRUD operation. When parent already has a deadline (from
// context.WithTimeout using the configured operation timeout), the remaining
// time is used so sequential polls share one budget and cannot stack to
// exceed the configured deadline. When there is no deadline, configured is
// returned unchanged.
func PollTimeout(parent context.Context, configured time.Duration) time.Duration {
	deadline, ok := parent.Deadline()
	if !ok {
		return configured
	}

	remaining := time.Until(deadline)
	if remaining < 0 {
		return 0
	}

	return remaining
}
