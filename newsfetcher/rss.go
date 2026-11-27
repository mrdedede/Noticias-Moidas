package newsfetcher

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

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
			PubDate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (q *RSSQuerier) getValidators(url string) validators {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	return q.cache[url]
}

func (q *RSSQuerier) setValidators(url string, v validators) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.cache[url] = v
}

func (q *RSSQuerier) Fetch(outlet MediaOutlet) ([]Article, error) {
	var articles []Article
	var errs []error
	for _, ep := range outlet.Endpoints {
		// Creation of the HTTP Request Agent
		req, err := http.NewRequest("GET", ep.Url.Hostname(), nil)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		req.Header.Set("User-Agent", q.UserAgent)
		// Checking Cache for requests
		v := q.getValidators(ep.Url.Hostname())
		if v.etag != "" {
			req.Header.Set("If-None-Match", v.etag)
		}
		if v.lastMod != "" {
			req.Header.Set("If-Modified-Since", v.lastMod)
		}
		// Making HTTP Request
		resp, err := q.Client.Do(req)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNotModified {
			continue // Nothing new for this endpoint
		}
		if resp.StatusCode != http.StatusOK {
			errs = append(errs, fmt.Errorf("Error fetching data: %s", resp.Status))
			continue
		}
		// Creating Cache validators

		q.setValidators(ep.Url.Hostname(), validators{
			etag:    resp.Header.Get("ETag"),
			lastMod: resp.Header.Get("Last-Modified"),
		})
		var doc rssDoc
		dec := xml.NewDecoder(resp.Body)
		dec.CharsetReader = charset.NewReaderLabel // handles ISO-8859-1, windows-1252, etc.
		err = dec.Decode(&doc)
		if err != nil {
			return nil, fmt.Errorf("Error Decoding the XML: %s", err.Error())
		}
		for _, it := range doc.Channel.Items {
			pub, _ := time.Parse(time.RFC1123Z, it.PubDate)
			art_url, err := url.Parse(it.Link)
			if err != nil {
				errs = append(errs, fmt.Errorf("Error getting URL: %s", err.Error()))
			}
			articles = append(articles, Article{
				Link:        art_url,
				Title:       it.Title,
				Description: it.Description,
				Published:   pub,
			})
		}
	}
	return articles, errors.Join(errs...)
}

func (c Config) NewRSSQuerier() RSSQuerier {
	return RSSQuerier{
		Client:    &http.Client{Timeout: c.Defaults.Timeout},
		UserAgent: c.Defaults.UserAgent,
		cache:     map[string]validators{},
	}
}
