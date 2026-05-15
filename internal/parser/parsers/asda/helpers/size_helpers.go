package helpers

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

var sizePattern = regexp.MustCompile(`^\s*([\d.]+)\s*([[:alpha:]]+)\s*$`)

func GetProductSize(htmlContent string) models.ProductSize {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return models.ProductSize{}
	}

	sizeSelection := doc.Find("p[data-locator=txt-pdp-weight-size]")
	if sizeSelection.Length() != 1 {
		return models.ProductSize{}
	}

	sizeNum, sizeUnit := GetProductSizeAndUnit(sizeSelection.Text())

	size := models.ProductSize{
		SizeDisplay: sizeSelection.Text(),
		NumericSize: sizeNum,
		SizeUnit:    sizeUnit,
	}
	return size
}

func GetProductSizeAndUnit(sizeText string) (size float64, unit string) {
	matches := sizePattern.FindStringSubmatch(strings.TrimSpace(sizeText))
	if len(matches) != 3 {
		return 0, ""
	}

	size, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, ""
	}
	unit = strings.TrimSpace(matches[2])
	return size, unit

}
