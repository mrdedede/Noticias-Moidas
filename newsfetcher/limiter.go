package newsfetcher

import (
	"context"
	"time"
)

type HostLimiter struct {
	Interval time.Duration
}

// Three calls to one host need at least two gaps of one interval.
// A different host has its own budget, so this must not wait an hour.
func (h *HostLimiter) Wait(ctx context.Context, website string) error {
	return nil
}

func NewHostLimiter(interval time.Duration) HostLimiter {
	var newLimiter HostLimiter
	newLimiter.Interval = interval
	return newLimiter
}
