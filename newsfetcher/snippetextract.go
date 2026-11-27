package newsfetcher

import (
	"context"
	"errors"
)

// SnippetExtractor takes the short description the feed carries. It's the last resort.
type SnippetExtractor struct{}

var _ Extractor = SnippetExtractor{}

func (e SnippetExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	text := plainText(art.Description)
	if text == "" {
		return Extraction{Method: MethodSnippet}, errors.New("feed item has no description")
	}
	return Extraction{Text: text, Method: MethodSnippet}, nil
}
