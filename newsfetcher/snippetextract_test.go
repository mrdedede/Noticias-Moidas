package newsfetcher

import (
	"context"
	"testing"
)

func TestSnippetExtractorUsesDescription(t *testing.T) {
	var ex SnippetExtractor
	got, err := ex.Extract(context.Background(), Article{Description: "Resumo do dia"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "Resumo do dia" || got.Method != MethodSnippet {
		t.Fatalf("got %+v", got)
	}
}

func TestSnippetExtractorFailsWhenEmpty(t *testing.T) {
	var ex SnippetExtractor
	if _, err := ex.Extract(context.Background(), Article{}); err == nil {
		t.Fatal("want error for an empty description")
	}
}
