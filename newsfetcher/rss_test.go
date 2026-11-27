package newsfetcher

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRSSQuerierFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<?xml version="1.0"?><rss><channel>
			<item><title>Oi</title><link>https://x/1</link>
			<pubDate>Mon, 02 Jan 2006 15:04:05 -0700</pubDate></item>
		</channel></rss>`))
	}))
	defer srv.Close()

	q := RSSQuerier{Client: srv.Client(), cache: map[string]validators{}}
	url, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	articles, err := q.Fetch(MediaOutlet{Endpoints: []Endpoint{{Url: url}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 || articles[0].Title != "Oi" {
		t.Fatalf("got %+v", articles)
	}
}

func TestRSSQuerierFetchStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{"not modified", http.StatusNotModified, false},
		{"server error", http.StatusInternalServerError, true},
		{"not found", http.StatusNotFound, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			q := RSSQuerier{Client: srv.Client(), cache: map[string]validators{}}
			url, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = q.Fetch(MediaOutlet{Endpoints: []Endpoint{{Url: url}}})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
