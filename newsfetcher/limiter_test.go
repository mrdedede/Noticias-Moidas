package newsfetcher

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHostLimiterSpacesRequestsPerHost(t *testing.T) {
	const interval = 50 * time.Millisecond
	l := NewHostLimiter(interval)
	ctx := context.Background()

	start := time.Now()
	for i := 0; i < 3; i++ {
		if err := l.Wait(ctx, "https://a.example/noticia"); err != nil {
			t.Fatal(err)
		}
	}
	// Three calls to one host need at least two gaps of one interval.
	if elapsed := time.Since(start); elapsed < 2*interval {
		t.Fatalf("3 requests took %v, want at least %v", elapsed, 2*interval)
	}
}

func TestHostLimiterDoesNotBlockOtherHosts(t *testing.T) {
	l := NewHostLimiter(time.Hour)

	if err := l.Wait(context.Background(), "https://a.example/1"); err != nil {
		t.Fatal(err)
	}
	// A different host has its own budget, so this must not wait an hour.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx, "https://b.example/1"); err != nil {
		t.Fatalf("second host blocked by the first: %v", err)
	}
}

func TestHostLimiterRespectsContextCancellation(t *testing.T) {
	l := NewHostLimiter(time.Hour)
	if err := l.Wait(context.Background(), "https://a.example/1"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := l.Wait(ctx, "https://a.example/2")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}
