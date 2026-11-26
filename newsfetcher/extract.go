package newsfetcher

import "context"

type Extraction struct {
	Text   string
	Method string // "feed", "html", "snippet"
}

type Extractor interface {
	Extract(ctx context.Context, art Article) (Extraction, error)
}

const (
	MethodHTML    = "html"
	MethodFeed    = "feed"
	MethodSnippet = "snippet"
)

// Should integrate all extractors into a single one
func NewChain(exts ...Extractor) Extractor {
	return nil
}
