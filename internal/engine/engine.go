package engine

import (
	"log"
	"strings"

	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser/parsers/asda"
)

type CrawlerEngine struct {
	parsers map[string]parser.Parser
}

func NewEngine() *CrawlerEngine {
	return &CrawlerEngine{
		parsers: map[string]parser.Parser{
			"asda.com": &asda.Parser{},
		},
	}
}

func (e *CrawlerEngine) ProcessURL(url string, htmlContent string) {
	var activeParser parser.Parser
	for domain, p := range e.parsers {
		if strings.Contains(url, domain) {
			activeParser = p
			break
		}
	}

	if activeParser == nil {
		log.Printf("No parser found for URL: %s", url)
		return
	}

	// Execute the code
	product, err := activeParser.ParseHTML(htmlContent)
	if err != nil {
		log.Printf("Error parsing product: %v", err)
		return
	}
	log.Printf("Successfully scraped product: %s\n", product.Name)
}
