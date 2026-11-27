package newsfetcher

import (
	"encoding/json"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

// Elements that start or end a visual block; text on either side gets a line break.
var blockTags = map[string]bool{
	"p": true, "div": true, "li": true, "br": true, "blockquote": true,
	"section": true, "article": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true,
}

// jsonLDBody reads "articleBody" from the page's JSON-LD metadata.
func jsonLDBody(doc *html.Node) string {
	for _, s := range findAll(doc, func(n *html.Node) bool {
		return n.Data == "script" && attr(n, "type") == "application/ld+json"
	}) {
		if s.FirstChild == nil {
			continue
		}
		var data any
		if json.Unmarshal([]byte(s.FirstChild.Data), &data) != nil {
			continue
		}
		if body := findString(data, "articleBody"); body != "" {
			return clean(body)
		}
	}
	return ""
}

// findString searches a decoded JSON value for the first non-empty string under key.
func findString(v any, key string) string {
	switch x := v.(type) {
	case map[string]any:
		if s, ok := x[key].(string); ok && s != "" {
			return s
		}
		for _, child := range x {
			if s := findString(child, key); s != "" {
				return s
			}
		}
	case []any:
		for _, child := range x {
			if s := findString(child, key); s != "" {
				return s
			}
		}
	}
	return ""
}

// itemPropBody reads the element marked itemprop="articleBody" (microdata).
func itemPropBody(doc *html.Node) string {
	return longestText(findAll(doc, func(n *html.Node) bool {
		return attr(n, "itemprop") == "articleBody"
	}))
}

// articleTagBody reads the <article> element with the most text.
func articleTagBody(doc *html.Node) string {
	return longestText(findAll(doc, func(n *html.Node) bool {
		return n.Data == "article"
	}))
}

// paragraphBody joins the paragraphs marked data-component-name="paragraph".
func paragraphBody(doc *html.Node) string {
	var paras []string
	for _, p := range findAll(doc, func(n *html.Node) bool {
		return attr(n, "data-component-name") == "paragraph"
	}) {
		var sb strings.Builder
		collectText(p, &sb)
		if t := clean(sb.String()); t != "" {
			paras = append(paras, t)
		}
	}
	return strings.Join(paras, "\n\n")
}

// longestText returns the cleaned text of whichever node has the most of it.
func longestText(nodes []*html.Node) string {
	var best string
	for _, n := range nodes {
		var sb strings.Builder
		collectText(n, &sb)
		if t := clean(sb.String()); len(t) > len(best) {
			best = t
		}
	}
	return best
}

// attr returns the value of an attribute, or "" if it's missing.
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// findAll collects every element under n that matches the condition.
func findAll(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	if n.Type == html.ElementNode && match(n) {
		out = append(out, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, findAll(c, match)...)
	}
	return out
}

// collectText writes the visible text under n, with a newline at each block boundary.
func collectText(n *html.Node, sb *strings.Builder) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "noscript":
			return
		}
	}
	if n.Type == html.TextNode {
		writeWords(sb, n.Data)
		return
	}
	block := n.Type == html.ElementNode && blockTags[n.Data]
	if block {
		sb.WriteString("\n")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collectText(c, sb)
	}
	if block {
		sb.WriteString("\n")
	}
}

// writeWords collapses whitespace inside a text node but keeps a space at its edges,
// so "<b>mundo</b> e" doesn't turn into "mundoe".
func writeWords(sb *strings.Builder, s string) {
	words := strings.Fields(s)
	if len(words) == 0 {
		return
	}
	if strings.TrimLeftFunc(s, unicode.IsSpace) != s {
		sb.WriteString(" ")
	}
	sb.WriteString(strings.Join(words, " "))
	if strings.TrimRightFunc(s, unicode.IsSpace) != s {
		sb.WriteString(" ")
	}
}

// clean turns collected text into one trimmed line per block, separated by blank lines.
func clean(s string) string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		if f := strings.Fields(line); len(f) > 0 {
			lines = append(lines, strings.Join(f, " "))
		}
	}
	return strings.Join(lines, "\n\n")
}

// plainText turns an HTML fragment into clean text, skipping script and style.
func plainText(fragment string) string {
	doc, err := html.Parse(strings.NewReader(fragment))
	if err != nil {
		return ""
	}
	var sb strings.Builder
	collectText(doc, &sb)
	return clean(sb.String())
}
