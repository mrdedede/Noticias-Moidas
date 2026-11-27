package newsfetcher

import (
	"context"
	"strings"
	"testing"
)

// filler returns n words of body text.
func filler(n int) string {
	return strings.TrimSpace(strings.Repeat("palavra ", n))
}

// full adds enough filler to s to pass the length check.
func full(s string) string {
	return s + "<p>" + filler(feedMinWords) + "</p>"
}

func TestFeedExtractor(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		wantContains []string
		wantAbsent   []string
		wantErr      bool
	}{
		{"strips tags", full("<p>Olá <b>mundo</b></p>"), []string{"Olá mundo"}, []string{"<b>"}, false},
		{"decodes entities", full("<p>Tom &amp; Jerry</p>"), []string{"Tom & Jerry"}, []string{"&amp;"}, false},
		{"drops script and style", full("<p>Oi</p><script>track()</script><style>p{}</style>"), []string{"Oi"}, []string{"track()", "p{}"}, false},
		{"no content", "", nil, nil, true},
		{"whitespace only", "<p>   </p>", nil, nil, true},
		{"podcast stub", "<p>" + filler(88) + "</p>", nil, nil, true},
		{"one word under minimum", "<p>" + filler(feedMinWords-1) + "</p>", nil, nil, true},
		{"exactly the minimum", "<p>" + filler(feedMinWords) + "</p>", nil, nil, false},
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
			if got.Method != MethodFeed {
				t.Errorf("method = %q, want %q", got.Method, MethodFeed)
			}
			for _, s := range tt.wantContains {
				if !strings.Contains(got.Text, s) {
					t.Errorf("text does not contain %q", s)
				}
			}
			for _, s := range tt.wantAbsent {
				if strings.Contains(got.Text, s) {
					t.Errorf("text still contains %q", s)
				}
			}
		})
	}
}
