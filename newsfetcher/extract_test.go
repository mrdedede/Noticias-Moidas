package newsfetcher

import (
	"context"
	"errors"
	"testing"
)

// fakeExtractor returns a fixed result or error and records whether it ran.
type fakeExtractor struct {
	text   string
	method string
	err    error
	called bool
}

func (f *fakeExtractor) Extract(ctx context.Context, a Article) (Extraction, error) {
	f.called = true
	if f.err != nil {
		return Extraction{}, f.err
	}
	return Extraction{Text: f.text, Method: f.method}, nil
}

func TestChainStopsAtFirstSuccess(t *testing.T) {
	feed := &fakeExtractor{text: "texto completo", method: MethodFeed}
	page := &fakeExtractor{text: "pagina", method: MethodHTML}

	got, err := NewChain(feed, page).Extract(context.Background(), Article{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != MethodFeed || got.Text != "texto completo" {
		t.Fatalf("got %+v, want feed extraction", got)
	}
	if page.called {
		t.Error("html step ran after the feed step succeeded")
	}
}

func TestChainFallsThroughInOrder(t *testing.T) {
	feed := &fakeExtractor{err: errors.New("no content")}
	page := &fakeExtractor{err: errors.New("404")}
	snippet := &fakeExtractor{text: "resumo", method: MethodSnippet}

	got, err := NewChain(feed, page, snippet).Extract(context.Background(), Article{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != MethodSnippet || got.Text != "resumo" {
		t.Fatalf("got %+v, want snippet extraction", got)
	}
}

func TestChainTreatsEmptyTextAsFailure(t *testing.T) {
	empty := &fakeExtractor{text: "   ", method: MethodFeed}
	snippet := &fakeExtractor{text: "resumo", method: MethodSnippet}

	got, err := NewChain(empty, snippet).Extract(context.Background(), Article{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != MethodSnippet {
		t.Fatalf("got method %q, want %q: blank text must not count as success", got.Method, MethodSnippet)
	}
}

func TestChainFailsWhenEveryStepFails(t *testing.T) {
	errA := errors.New("feed failed")
	errB := errors.New("page failed")

	_, err := NewChain(
		&fakeExtractor{err: errA},
		&fakeExtractor{err: errB},
	).Extract(context.Background(), Article{})

	if err == nil {
		t.Fatal("want error when every step fails")
	}
	if !errors.Is(err, errA) || !errors.Is(err, errB) {
		t.Errorf("err = %v, want both step errors joined", err)
	}
}
