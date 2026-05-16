package parser

import (
	"encoding/json"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func CleanPrice(raw string) float64 {
	re := regexp.MustCompile(`[0-9.]+`)
	match := re.FindString(raw)
	price, _ := strconv.ParseFloat(match, 64)
	return price
}

func ParseSelection(html string) (*goquery.Selection, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	return doc.Selection, nil
}

func ExtractJSONLD(selection *goquery.Selection, targetType string) string {
	if selection == nil {
		return ""
	}

	targetType = normalizeJSONLDType(targetType)

	var jsonLD string
	selection.Find(`script[type="application/ld+json"]`).EachWithBreak(func(_ int, scriptSelection *goquery.Selection) bool {
		block := strings.TrimSpace(scriptSelection.Text())
		if block == "" {
			return true
		}

		if targetType == "" || jsonLDContainsType(block, targetType) {
			jsonLD = block
			return false
		}

		return true
	})

	log.Printf("Extracted JSON-LD: %s", jsonLD)

	return jsonLD
}

func jsonLDContainsType(raw string, targetType string) bool {
	var payload any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return false
	}

	return hasJSONLDType(payload, targetType)
}

func hasJSONLDType(value any, targetType string) bool {
	switch v := value.(type) {
	case map[string]any:
		if matchesJSONLDType(v["@type"], targetType) {
			return true
		}

		for _, nested := range v {
			if hasJSONLDType(nested, targetType) {
				return true
			}
		}
	case []any:
		for _, nested := range v {
			if hasJSONLDType(nested, targetType) {
				return true
			}
		}
	}

	return false
}

func matchesJSONLDType(value any, targetType string) bool {
	switch v := value.(type) {
	case string:
		return normalizeJSONLDType(v) == targetType
	case []any:
		for _, entry := range v {
			if matchesJSONLDType(entry, targetType) {
				return true
			}
		}
	}

	return false
}

func normalizeJSONLDType(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, "/")

	lastSlash := strings.LastIndex(value, "/")
	lastHash := strings.LastIndex(value, "#")
	if cut := max(lastSlash, lastHash); cut >= 0 && cut < len(value)-1 {
		value = value[cut+1:]
	}

	return value
}
