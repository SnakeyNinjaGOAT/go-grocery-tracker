package engine

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/fetcher"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser/parsers/asda"
	"github.com/chromedp/chromedp"
)

type CrawlerEngine struct {
	fetchers map[string]fetcher.Fetcher
	parsers  map[string]parser.Parser
}

func NewEngine() *CrawlerEngine {
	return &CrawlerEngine{
		fetchers: map[string]fetcher.Fetcher{
			"asda.com": fetcher.NewAsdaFetcher(),
		},
		parsers: map[string]parser.Parser{
			"asda.com": &asda.Parser{},
		},
	}
}

func (e *CrawlerEngine) ProcessURL(url string) {
	var activeParser parser.Parser
	var activeFetcher fetcher.Fetcher
	for domain, p := range e.parsers {
		if strings.Contains(url, domain) {
			activeParser = p
			activeFetcher = e.fetchers[domain]
			break
		}
	}

	if activeParser == nil {
		log.Printf("No parser found for URL: %s", url)
		return
	}

	if activeFetcher == nil {
		log.Printf("No fetcher found for URL: %s", url)
		return
	}
	browserCtx, cancelBrowser := chromedp.NewContext(context.Background())
	defer cancelBrowser()
	res, err := activeFetcher.FetchPage(browserCtx, url)
	if err != nil {
		log.Printf("Error fetching page: %v", err)
		return
	}
	fmt.Println(res.InterceptedJSON)
	product, _, _ := activeParser.ParseHTML(res.HTMLContent, res.InterceptedJSON)

	log.Printf("Successfully scraped product: %s\n", product.Name)

}
