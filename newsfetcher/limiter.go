package newsfetcher

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

type HostLimiter struct {
	Interval time.Duration
	mutex    sync.Mutex
	next     map[string]time.Time
}

func (h *HostLimiter) Wait(ctx context.Context, website *url.URL) error {
	host := strings.ToLower(website.Hostname())
	if host == "" {
		return fmt.Errorf("limiter: URL given has no host")
	}
	h.mutex.Lock() // Locks the Mutex of the limiter
	now := time.Now()
	slot := h.next[host]
	if slot.Before(now) {
		slot = now // If the next slot for the host is before the current, update it
	}
	h.next[host] = slot.Add(h.Interval) // Adds the next call for host
	h.mutex.Unlock()                    // Unlock the Limiter

	// Create timer
	wait := slot.Sub(now)
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C: // If the timer is over, just return nil
		return nil
	case <-ctx.Done():
		return ctx.Err() // If the caller gives up first, return an error
	}
}

func NewHostLimiter(interval time.Duration) *HostLimiter {
	var newLimiter HostLimiter
	newLimiter.Interval = interval
	newLimiter.next = map[string]time.Time{}
	return &newLimiter
}
