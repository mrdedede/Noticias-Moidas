package newsfetcher

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func parseHTML(t *testing.T, src string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func parseFixture(t *testing.T, name string) *html.Node {
	t.Helper()
	f, err := os.Open("../testdata/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := html.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestJSONLDBody(t *testing.T) {
	doc := parseHTML(t, `<html><head>
		<script type="application/ld+json">{"@type":"NewsArticle","articleBody":"Corpo do texto."}</script>
		</head><body></body></html>`)
	if got := jsonLDBody(doc); got != "Corpo do texto." {
		t.Errorf("jsonLDBody = %q, want %q", got, "Corpo do texto.")
	}
}

func TestJSONLDBodyMissing(t *testing.T) {
	doc := parseHTML(t, `<html><body><p>Sem JSON-LD.</p></body></html>`)
	if got := jsonLDBody(doc); got != "" {
		t.Errorf("jsonLDBody = %q, want empty", got)
	}
}

func TestItemPropBody(t *testing.T) {
	doc := parseHTML(t, `<html><body>
		<nav>Menu do site</nav>
		<div itemprop="articleBody"><p>Primeiro.</p><script>track()</script><p>Segundo.</p></div>
		</body></html>`)
	got := itemPropBody(doc)
	if !strings.Contains(got, "Primeiro.") || !strings.Contains(got, "Segundo.") {
		t.Errorf("itemPropBody = %q, missing the paragraphs", got)
	}
	if strings.Contains(got, "Menu do site") || strings.Contains(got, "track()") {
		t.Errorf("itemPropBody = %q, contains nav or script text", got)
	}
}

func TestItemPropBodyMissing(t *testing.T) {
	doc := parseHTML(t, `<html><body><p>Sem itemprop.</p></body></html>`)
	if got := itemPropBody(doc); got != "" {
		t.Errorf("itemPropBody = %q, want empty", got)
	}
}

func TestArticleTagBodyPicksLongest(t *testing.T) {
	// The first article is a short sidebar card, so the longer one must win.
	doc := parseHTML(t, `<html><body>
		<article><p>Chamada curta.</p></article>
		<article><p>Texto principal da notícia, bem mais longo que a chamada.</p></article>
		</body></html>`)
	got := articleTagBody(doc)
	if !strings.Contains(got, "Texto principal") {
		t.Errorf("articleTagBody = %q, want the longest article", got)
	}
	if strings.Contains(got, "Chamada curta.") {
		t.Errorf("articleTagBody = %q, picked the short sidebar", got)
	}
}

func TestArticleTagBodyMissing(t *testing.T) {
	doc := parseHTML(t, `<html><body><p>Sem article.</p></body></html>`)
	if got := articleTagBody(doc); got != "" {
		t.Errorf("articleTagBody = %q, want empty", got)
	}
}

func TestParagraphBodyJoinsOnlyMarkedParagraphs(t *testing.T) {
	doc := parseHTML(t, `<html><body>
		<p data-component-name="paragraph">Um.</p>
		<p>Fora da lista.</p>
		<p data-component-name="paragraph">Dois.</p>
		</body></html>`)
	want := "Um.\n\nDois."
	if got := paragraphBody(doc); got != want {
		t.Errorf("paragraphBody = %q, want %q", got, want)
	}
}

func TestParagraphBodyMissing(t *testing.T) {
	doc := parseHTML(t, `<html><body><p>Sem marcador.</p></body></html>`)
	if got := paragraphBody(doc); got != "" {
		t.Errorf("paragraphBody = %q, want empty", got)
	}
}

// Each outlet's fixture must be read by the strategy that matches its markup,
// and the result must contain a sentence from the real article.
func TestFixturesByOutlet(t *testing.T) {
	tests := []struct {
		fixture  string
		strategy func(*html.Node) string
		sentence string
	}{
		{"gazeta", jsonLDBody, "A cadeira de número 13 na sucessão histórica do Supremo Tribunal Federal"},
		{"g1", itemPropBody, "relata que dezenas de brasileiros"},
		{"folha", itemPropBody, "Pablo Hernández de Cos deve ser o próximo presidente do BCE"},
		{"apublica", articleTagBody, "O ajuste fiscal, muito cobrado por alguns economistas"},
		{"intercept", articleTagBody, "Flávio Bolsonaro viajou para os Estados Unidos"},
		{"estadao", paragraphBody, "O Ibovespa hoje ganha fôlego com a sondagem do presidente Lula"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			doc := parseFixture(t, tt.fixture)
			got := tt.strategy(doc)
			if got == "" {
				t.Fatal("strategy returned no text for the real page")
			}
			if !strings.Contains(got, tt.sentence) {
				t.Errorf("text does not contain the expected sentence %q", tt.sentence)
			}
		})
	}
}
