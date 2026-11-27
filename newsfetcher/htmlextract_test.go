package newsfetcher

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHTMLExtractorReadsArticleBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body>
			<nav>Menu do site</nav>
			<article><p>Primeiro parágrafo.</p><p>Segundo parágrafo.</p></article>
			<footer>Rodapé</footer>
		</body></html>`)
	}))
	defer srv.Close()

	hostLimiter := NewHostLimiter(0)
	ex := NewHTMLExtractor(srv.Client(), hostLimiter)
	url, err := url.Parse(srv.URL)
	got, err := ex.Extract(context.Background(), Article{Link: url})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != MethodHTML {
		t.Errorf("method = %q, want %q", got.Method, MethodHTML)
	}
	if !strings.Contains(got.Text, "Primeiro parágrafo.") || !strings.Contains(got.Text, "Segundo parágrafo.") {
		t.Errorf("text %q is missing the article paragraphs", got.Text)
	}
	if strings.Contains(got.Text, "Menu do site") || strings.Contains(got.Text, "Rodapé") {
		t.Errorf("text %q still contains navigation or footer", got.Text)
	}
}

func TestHTMLExtractorFails(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ""},
		{"server error", http.StatusInternalServerError, ""},
		{"no article body", http.StatusOK, `<html><body><nav>Só menu</nav></body></html>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer srv.Close()
			hostLimiter := NewHostLimiter(0)
			ex := NewHTMLExtractor(srv.Client(), hostLimiter)
			url, err := url.Parse(srv.URL)
			got, err := ex.Extract(context.Background(), Article{Link: url})
			if err == nil {
				t.Fatalf("want error, got %+v", got)
			}
		})
	}
}
