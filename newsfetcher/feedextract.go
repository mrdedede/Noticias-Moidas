package newsfetcher

import (
	"context"
	"net/http"
)

type FeedExtractor struct {
	Client  *http.Client
	Limiter HostLimiter
}

var _ Extractor = (*FeedExtractor)(nil)

func (e *FeedExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	return Extraction{}, nil
}

func NewFeedExtractor(client *http.Client, limiter HostLimiter) FeedExtractor {
	var extractor FeedExtractor
	return extractor
}
