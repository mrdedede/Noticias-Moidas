package newsfetcher

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	MethodHTML    = "html"
	MethodFeed    = "feed"
	MethodSnippet = "snippet"
)

type Extraction struct {
	Text   string
	Method string // "feed", "html", "snippet"
}

type Extractor interface {
	Extract(ctx context.Context, art Article) (Extraction, error)
}

type chain []Extractor

func (c chain) Extract(ctx context.Context, art Article) (Extraction, error) {
	var errs []error
	for _, e := range c {
		res, err := e.Extract(ctx, art)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if strings.TrimSpace(res.Text) == "" {
			errs = append(errs, fmt.Errorf("No content found for this article"))
			continue
		}
		return res, nil
	}
	return Extraction{}, errors.Join(errs...)
}

func NewChain(exts ...Extractor) Extractor {
	return chain(exts)
}
