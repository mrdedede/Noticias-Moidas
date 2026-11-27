package newsfetcher

import (
	"context"
	"fmt"
	"strings"
)

// feedMinWords is the shortest feed content accepted as the full article.
// Shorter content is usually a teaser or a player page, so the chain falls
// through to the HTML step. Chosen from a sample: the shortest real article
// was 414 words, and the podcast stub was 88.
const feedMinWords = 150

// FeedExtractor takes the full text the feed already carries (content:encoded).
type FeedExtractor struct{}

var _ Extractor = FeedExtractor{}

func (e FeedExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	text := plainText(art.Content)
	if n := len(strings.Fields(text)); n < feedMinWords {
		return Extraction{Method: MethodFeed}, fmt.Errorf("feed content has %d words, want at least %d", n, feedMinWords)
	}
	return Extraction{Text: text, Method: MethodFeed}, nil
}
