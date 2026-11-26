package newsfetcher

import (
	"context"
	"net/http"
)

type HtmlExtractor struct {
	Client  *http.Client
	Limiter HostLimiter
}

var _ Extractor = (*HtmlExtractor)(nil)

func (e *HtmlExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	return Extraction{}, nil
}

func NewHTMLExtractor(client *http.Client, limiter HostLimiter) HtmlExtractor {
	var extractor HtmlExtractor
	return extractor
}
