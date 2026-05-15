package asda

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser/parsers/asda/helpers"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

type Parser struct{}

func (p *Parser) ParseHTML(htmlContent string) (*models.GroceryProduct, error) {
	asdaProductSchema := ParseAsdaProduct(htmlContent)
	nutritionalFacts, err := ParseNutritionalValue(htmlContent)
	if err != nil {
		log.Printf("Error parsing ASDA nutritional facts: %v", err)
		return nil, err
	}
	priceInfo := helpers.GetPriceInfo(htmlContent)
	groceryProduct := SchemaProductToGroceryProduct(asdaProductSchema)
	grocerySize := helpers.GetProductSize(htmlContent)
	groceryProduct.Nutrition = nutritionalFacts
	groceryProduct.Pricing = priceInfo
	groceryProduct.Size = grocerySize
	return &groceryProduct, nil
}

type offers struct {
	PriceCurrency string  `json:"priceCurrency"`
	Price         float64 `json:"price"`
	Availability  string  `json:"availability"` // "https://schema.org/InStock"
}

type brand struct {
	Name string `json:"name"`
}
type SchemaProduct struct {
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Brand       brand  `json:"brand"`
	Offers      offers `json:"offers"`
}

func (p *Parser) ExtractPID(url string) string {
	// PID is located at the end of an ASDA product URL
	// e.g., https://www.asda.com/groceries/product/beef-burgers-bbq/summer-grill-by-asda-4-big-smash-burgers-390g/9341164
	urlComponents := strings.Split(url, "/")
	if len(urlComponents) == 1 {
		return ""
	}
	lastComponent := urlComponents[len(urlComponents)-1]
	_, err := strconv.ParseInt(lastComponent, 10, 64)
	if err != nil {
		return ""
	}

	return lastComponent
}

func ParseAsdaProduct(html string) SchemaProduct {
	jsonld := parser.ExtractJSONLD(html, "Product")

	var product SchemaProduct
	err := json.Unmarshal([]byte(jsonld), &product)

	if err != nil {
		log.Printf("Error parsing ASDA product: %v", err)
		return SchemaProduct{}
	}

	return product
}

func SchemaProductToGroceryProduct(schemaProduct SchemaProduct) models.GroceryProduct {
	groceryProduct := models.GroceryProduct{
		Brand:       schemaProduct.Brand.Name,
		Name:        schemaProduct.Name,
		Description: schemaProduct.Description,
		ScrapedAt:   time.Now().Unix(),
	}

	return groceryProduct
}

// ASDA nutritional facts do not contain serving sizes

func ParseNutritionalValue(htmlContent string) (models.NutritionalFacts, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		log.Println("Error: " + err.Error())
		return models.NutritionalFacts{}, err
	}

	nutritionalFacts := models.NutritionalFacts{
		CustomAttributes: make(map[string]string),
	}

	nutritionalTable := doc.Find("table.chakra-table").First()
	tableRows := nutritionalTable.Find("tbody tr")
	if tableRows.Length() == 0 {
		tableRows = doc.Find("tbody tr")
	}
	if tableRows.Length() == 0 {
		tableRows = doc.Find("tr")
	}
	if tableRows.Length() == 0 {
		return nutritionalFacts, fmt.Errorf("nutritional table rows not found")
	}

	for _, tableRow := range tableRows.Nodes {
		row := goquery.NewDocumentFromNode(tableRow).Selection
		cells := row.Find("td")
		if cells.Length() < 2 {
			continue
		}

		label := normalizeCellText(cells.First().Text())
		value := normalizeCellText(cells.Eq(1).Text())
		if label == "" || value == "" {
			continue
		}

		switch label {
		case fmt.Sprintf("%v kcal", models.Energy):
			calories, err := strconv.ParseInt(value, 10, 16)
			if err != nil { // Calories are required
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.Calories = int16(calories)
		case fmt.Sprintf("%v", models.Fat):
			grams, err := getFloatFromGrams(value)
			if err != nil {
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.TotalFatGrams = grams
		case fmt.Sprintf("%v", models.Carbohydrate):
			grams, err := getFloatFromGrams(value)
			if err != nil {
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.CarbsGrams = grams
		case fmt.Sprintf("%v", models.Protein):
			grams, err := getFloatFromGrams(value)
			if err != nil {
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.ProteinGrams = grams
		default:
			nutritionalFacts.CustomAttributes[label] = value
		}
	}
	return nutritionalFacts, nil
}

func normalizeCellText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func getFloatFromGrams(grams string) (float64, error) {
	sanitizedGrams := strings.TrimSpace(grams)
	sanitizedGrams = strings.TrimLeft(sanitizedGrams, "<>~ ")

	if !strings.HasSuffix(sanitizedGrams, "g") {
		return 0.00, fmt.Errorf("invalid grams string: %v", grams)
	}

	floatValue, err := strconv.ParseFloat(strings.TrimSuffix(sanitizedGrams, "g"), 64)
	if err != nil {
		return 0.00, err
	}
	return floatValue, nil
}
