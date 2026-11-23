package main

import (
	"fmt"
	newsfetcher "newsfeed/news_fetcher"
)

func main() {
	cfg, err := newsfetcher.LoadConfig("sources.yaml")
	if err != nil {
		panic(err.Error())
	}

	q := cfg.NewRSSQuerier()
	for _, outlet := range cfg.Sources {
		articles, err := q.Fetch(outlet)
		if err != nil {
			fmt.Println(err.Error())
		}
		for _, article := range articles {
			fmt.Println(article.Title)
		}
	}
}
