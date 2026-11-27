package newsfetcher

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"

	"golang.org/x/net/html/charset"
)

type validators struct {
	etag,
	lastMod string
}

type RSSQuerier struct {
	Client    *http.Client
	UserAgent string
	mutex     sync.Mutex
	cache     map[string]validators
}

var _ Querier = (*RSSQuerier)(nil)

type rssDoc struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			Content     string `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
			PubDate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (q *RSSQuerier) getValidators(key string) validators {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	return q.cache[key]
}

func (q *RSSQuerier) setValidators(key string, v validators) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.cache[key] = v
}

func (q *RSSQuerier) Fetch(outlet MediaOutlet) ([]Article, error) {
	var articles []Article
	var errs []error
	for _, ep := range outlet.Endpoints {
		arts, err := q.fetchEndpoint(ep.Url)
		articles = append(articles, arts...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return articles, errors.Join(errs...)
}

// fetchEndpoint returns the articles it could read, plus an error describing what it couldn't.
func (q *RSSQuerier) fetchEndpoint(endpoint *url.URL) ([]Article, error) {
	key := endpoint.String()
	req, err := http.NewRequest("GET", key, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", q.UserAgent)
	v := q.getValidators(key)
	if v.etag != "" {
		req.Header.Set("If-None-Match", v.etag)
	}
	if v.lastMod != "" {
		req.Header.Set("If-Modified-Since", v.lastMod)
	}
	resp, err := q.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, nil // Nothing new for this endpoint
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Error fetching %s: %s", key, resp.Status)
	}
	q.setValidators(key, validators{
		etag:    resp.Header.Get("ETag"),
		lastMod: resp.Header.Get("Last-Modified"),
	})

	var doc rssDoc
	dec := xml.NewDecoder(resp.Body)
	dec.CharsetReader = charset.NewReaderLabel // handles ISO-8859-1, windows-1252, etc.
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("Error decoding the XML from %s: %w", key, err)
	}

	var articles []Article
	var itemErrs []error
	for _, it := range doc.Channel.Items {
		link, err := url.Parse(it.Link)
		if err != nil {
			itemErrs = append(itemErrs, fmt.Errorf("bad link %q: %w", it.Link, err))
			continue // an article without a link can't be fetched later
		}
		pub, err := ParseDate(it.PubDate)
		if err != nil {
			itemErrs = append(itemErrs, fmt.Errorf("%s: %w", it.Link, err))
		}
		articles = append(articles, Article{
			Link:        link,
			Title:       it.Title,
			Content:     it.Content,
			Description: it.Description,
			Published:   pub,
		})
	}
	return articles, errors.Join(itemErrs...)
}

func (c Config) NewRSSQuerier() RSSQuerier {
	return RSSQuerier{
		Client:    &http.Client{Timeout: c.Defaults.Timeout},
		UserAgent: c.Defaults.UserAgent,
		cache:     map[string]validators{},
	}
}
