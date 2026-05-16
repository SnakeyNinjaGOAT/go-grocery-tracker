package helpers

import (
	"errors"
	"log"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

const rollbackLink = "www.asda.com/groceries/rollback"

var bundleOfferPattern = regexp.MustCompile(`(?i)(?:any\s+)?\d+\s+for\s+£?\d+(?:\.\d+)?`)

func GetPriceInfo(selection *goquery.Selection) models.PriceInfo {
	// GetPromoINFO
	promo := GetPromoInfo(selection)
	breakdown, unitOfMeasure := getBreakDownAndUnitOfMeasure(selection)

	priceInfo := populatePriceInfo(selection, promo, breakdown, unitOfMeasure)
	return priceInfo
}

func populatePriceInfo(selection *goquery.Selection, promo *models.Promo, breakdownPrice float64, unitOfMeasure string) models.PriceInfo {
	priceInfo := models.PriceInfo{}
	priceInfo.BreakdownPrice = breakdownPrice
	priceInfo.UnitOfMeasure = unitOfMeasure
	if promo != nil {
		priceInfo.Promo = promo
	}

	if selection == nil {
		return models.PriceInfo{}
	}

	priceSelection := selection.Find("div[data-locator=txt-pdp-product-price]")
	if priceSelection.Length() != 0 && priceSelection.Children().Length() == 1 {
		priceInfo.OriginPrice = parser.CleanPrice(priceSelection.Text())
	} else if priceSelection.Length() != 0 && priceSelection.Children().Length() == 2 {
		priceInfo.OriginPrice = parser.CleanPrice(priceSelection.Children().First().Text())
		if priceInfo.Promo == nil {
			priceInfo.Promo = &models.Promo{}
		}
		priceInfo.Promo.PromoPrice = parser.CleanPrice(priceSelection.Children().Last().Text())
	}

	priceInfo.IsOnSale = promo != nil && (promo.PromoPrice != 0.00 || promo.IsBundle)

	return priceInfo
}

func getBreakDownAndUnitOfMeasure(selection *goquery.Selection) (float64, string) {
	if selection == nil {
		return 0.00, ""
	}

	unitOfMeasureText := selection.Find("div[data-locator=txt-pdp-product-price-per-kg]").Text() // FORMAT "(price/unitofmeasure)"
	unitOfMeasureComponents := strings.Split(strings.TrimSpace(unitOfMeasureText), "/")
	if len(unitOfMeasureComponents) != 2 {
		return 0.00, ""
	}

	unitOfMeasure := unitOfMeasureComponents[1]
	breakdownText := unitOfMeasureComponents[0]
	if len(breakdownText) < 2 || len(unitOfMeasure) < 2 {
		return 0.00, ""
	}

	return getBreakDownPrice(breakdownText[1:]), unitOfMeasure[:len(unitOfMeasure)-1] // strips the leading "(" and trailing ")" brackets

}

func getBreakDownPrice(breakdownText string) float64 {
	priceNumber := parser.CleanPrice(breakdownText)
	if unicode.IsDigit(rune(breakdownText[0])) { // Pricing is in format dd.d+p
		return priceNumber / 100.0
	}
	// Pricing is in format £d+.dd
	return priceNumber
}

func GetPromoInfo(selection *goquery.Selection) *models.Promo {
	promo := models.Promo{}

	if selection == nil {
		return nil
	}

	isRollback := selection.Find("img[alt='Rollback']").Length() != 0
	//unitOfMeasure := getUnitMeasure(htmlContent)
	if isRollback {
		promo.PromoText = "Rollback"
		promo.PromoLink = rollbackLink
	}

	productOffer := selection.Find("a[data-locator=lnk-product-offer]")
	isProductOffer := productOffer.Length() != 0
	if isProductOffer {
		promo.PromoText = getPromoText(productOffer)
		promo.PromoLink = productOffer.AttrOr("href", "")

		requiredQuantity, bundlePrice, err := extractQuantityAndBundlePrice(promo.PromoText)
		if err != nil {
			log.Printf("Error parsing product offer: %v", err)
			return nil
		}

		promo.RequiredQuantity = requiredQuantity
		promo.BundlePrice = bundlePrice
		promo.UnitPriceInBundle = bundlePrice / float64(requiredQuantity)
	}

	promo.IsBundle = isProductOffer

	return &promo

}

func getPromoText(productOffer *goquery.Selection) string {
	text := normalizePromoText(productOffer.Text())
	if text != "" {
		return text
	}

	productOffer.Children().Each(func(_ int, selection *goquery.Selection) {
		if text != "" {
			return
		}

		candidate := normalizePromoText(selection.Text())
		if candidate != "" {
			text = candidate
		}
	})

	return text
}

func normalizePromoText(text string) string {
	normalized := strings.Join(strings.Fields(strings.TrimSpace(text)), " ")
	if normalized == "" {
		return ""
	}

	if bundleText := bundleOfferPattern.FindString(normalized); bundleText != "" {
		return bundleText
	}

	return collapseRepeatedText(normalized)
}

func collapseRepeatedText(text string) string {
	for unitLen := 1; unitLen <= len(text)/2; unitLen++ {
		if len(text)%unitLen != 0 {
			continue
		}

		unit := text[:unitLen]
		if strings.Repeat(unit, len(text)/unitLen) == text {
			return strings.TrimSpace(unit)
		}
	}

	return text
}

func extractQuantityAndBundlePrice(productOfferText string) (int, float64, error) {

	re := regexp.MustCompile(`(\d+)\s+for\s+[^\d\s]*([0-9.]+)`)

	matches := re.FindStringSubmatch(productOfferText)
	if len(matches) != 3 {
		return 0, 0, errors.New("invalid product offer text: " + productOfferText)
	}
	quantity, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, 0, errors.New("invalid quantity: " + matches[1])
	}
	bundlePrice, err := strconv.ParseFloat(matches[2], 64)
	if err != nil {
		return 0, 0, errors.New("invalid bundle price: " + matches[2])
	}

	log.Printf("Parsed -> Qty: %d, Price: %.2f\n", quantity, bundlePrice)
	return quantity, bundlePrice, nil
}
