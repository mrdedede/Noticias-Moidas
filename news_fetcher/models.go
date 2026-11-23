package newsfetcher

import "time"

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
