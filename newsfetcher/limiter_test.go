package newsfetcher

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestHostLimiterSpacesRequestsPerHost(t *testing.T) {
	const interval = 50 * time.Millisecond
	l := NewHostLimiter(interval)
	ctx := context.Background()

	start := time.Now()
	for i := 0; i < 3; i++ {
		url, _ := url.Parse("https://a.example/noticia")
		if err := l.Wait(ctx, url); err != nil {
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

	url, _ := url.Parse("https://a.example/1")
	if err := l.Wait(context.Background(), url); err != nil {
		t.Fatal(err)
	}
	// A different host has its own budget, so this must not wait an hour.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	url, _ = url.Parse("https://b.example/1")
	if err := l.Wait(ctx, url); err != nil {
		t.Fatalf("second host blocked by the first: %v", err)
	}
}

func TestHostLimiterRespectsContextCancellation(t *testing.T) {
	l := NewHostLimiter(time.Hour)
	url, _ := url.Parse("https://a.example/1")
	if err := l.Wait(context.Background(), url); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	url, _ = url.Parse("https://a.example/2")
	err := l.Wait(ctx, url)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestHostLimiterRejectsURLWithoutHost(t *testing.T) {
	// url.Parse accepts these without error, but neither names a host.
	for _, raw := range []string{"", "a.example/noticia"} {
		t.Run(raw, func(t *testing.T) {
			l := NewHostLimiter(time.Hour)
			u, err := url.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			if err := l.Wait(context.Background(), u); err == nil {
				t.Fatalf("Wait(%q) = nil, want error for a URL with no host", raw)
			}
		})
	}
}
