package newsfetcher

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/net/html"
)

type HtmlExtractor struct {
	Client  *http.Client
	Limiter *HostLimiter
}

var bodyStrategies = []func(*html.Node) string{
	jsonLDBody,
	itemPropBody,
	articleTagBody,
	paragraphBody,
}

var _ Extractor = (*HtmlExtractor)(nil)

func (e *HtmlExtractor) Extract(ctx context.Context, art Article) (Extraction, error) {
	finalExt := Extraction{
		Method: MethodHTML,
	}
	node, err := e.fetch(ctx, art)
	if err != nil {
		return finalExt, fmt.Errorf("Error parsing HTML for news: %s", err.Error())
	}
	for _, strat := range bodyStrategies {
		if text := strat(node); text != "" {
			finalExt.Text = text
			return finalExt, nil
		}
	}
	return finalExt, fmt.Errorf("No text found for this outlet")
}

func (e *HtmlExtractor) fetch(ctx context.Context, art Article) (*html.Node, error) {
	// Limit the calls
	if err := e.Limiter.Wait(ctx, art.Link); err != nil {
		return nil, err
	}
	// HTTP GET the link
	resp, err := e.Client.Get(art.Link.String())
	defer resp.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("Error performing HTTP request: %s", err.Error())
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP Request failed with status: %s", resp.Status)
	}
	return html.Parse(resp.Body)
}

func NewHTMLExtractor(client *http.Client, limiter *HostLimiter) HtmlExtractor {
	return HtmlExtractor{
		Client:  client,
		Limiter: limiter,
	}
}
