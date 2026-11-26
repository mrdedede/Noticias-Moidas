package newsfetcher

import (
	"context"
	"testing"
)

func TestFeedExtractor(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantText string
		wantErr  bool
	}{
		{"strips tags", "<p>Olá <b>mundo</b></p>", "Olá mundo", false},
		{"decodes entities", "<p>Tom &amp; Jerry</p>", "Tom & Jerry", false},
		{"drops script and style", "<p>Oi</p><script>track()</script><style>p{}</style>", "Oi", false},
		{"no content", "", "", true},
		{"whitespace only", "<p>   </p>", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ex FeedExtractor
			// Description is set so the test shows the feed step ignores it.
			got, err := ex.Extract(context.Background(), Article{
				Content:     tt.content,
				Description: "só resumo",
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.Text != tt.wantText || got.Method != MethodFeed {
				t.Fatalf("got %+v, want text %q with method %q", got, tt.wantText, MethodFeed)
			}
		})
	}
}
