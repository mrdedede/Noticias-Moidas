package newsfetcher

import (
	"context"
	"net/http"
)

type SnippetExtractor struct {
	Client  *http.Client
	Limiter HostLimiter
}

var _ Extractor = (*SnippetExtractor)(nil)

func (e *SnippetExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	return Extraction{}, nil
}

func NewSnippetExtractor(client *http.Client, limiter HostLimiter) SnippetExtractor {
	var extractor SnippetExtractor
	return extractor
}
