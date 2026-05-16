package parser

import (
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

type Parser interface {
	ExtractPID(url string) string
	ParseHTML(htmlContent, interceptedJSON string) (*models.GroceryProduct, models.DiscoveredLinks, error)
}
