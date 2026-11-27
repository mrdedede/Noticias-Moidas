package newsfetcher

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestRSSQuerierReadsContentEncoded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<?xml version="1.0"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"><channel>
	<item>
		<title>Com texto</title>
		<link>https://x/1</link>
		<description>Resumo</description>
		<content:encoded><![CDATA[<p>Texto completo.</p>]]></content:encoded>
		<pubDate>Mon, 02 Jan 2006 15:04:05 -0700</pubDate>
	</item>
	<item>
		<title>Sem texto</title>
		<link>https://x/2</link>
		<description>Só resumo</description>
		<pubDate>Mon, 02 Jan 2006 15:04:05 -0700</pubDate>
	</item>
</channel></rss>`))
	}))
	defer srv.Close()

	endpoint, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := RSSQuerier{Client: srv.Client(), cache: map[string]validators{}}
	articles, err := q.Fetch(MediaOutlet{Endpoints: []Endpoint{{Url: endpoint}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 {
		t.Fatalf("got %d articles, want 2", len(articles))
	}
	if articles[0].Content != "<p>Texto completo.</p>" {
		t.Errorf("Content = %q, want the content:encoded HTML", articles[0].Content)
	}
	if articles[1].Content != "" {
		t.Errorf("Content = %q for an item without content:encoded, want empty", articles[1].Content)
	}
}
