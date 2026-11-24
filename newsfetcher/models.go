package newsfetcher

import (
	"fmt"
	"strings"
	"time"
)

var pubDateLayouts = []string{
	time.RFC1123,
	time.RFC1123Z,
	time.RFC3339,
	time.RFC822,
	time.RFC822Z,
	time.RFC850,
}

func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range pubDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("Could not parse the date for the current provider")
}

type MediaOutlet struct {
	Name        string     `yaml:"name"`
	Country     string     `yaml:"country"`
	Positioning string     `yaml:"positioning"`
	Strategy    string     `yaml:"strategy"`
	Endpoints   []Endpoint `yaml:"endpoints"`
}

type Endpoint struct {
	Url string `yaml:"url"`
}

type Article struct {
	Link        string
	Title       string
	Description string
	Published   time.Time
}

type Querier interface {
	Fetch(m MediaOutlet) ([]Article, error)
}

type Extraction struct {
	Text   string
	Method string // "feed", "html", "snippet"
}
