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

func (p *Parser) ParseHTML(htmlContent, interceptedJSON string) (*models.GroceryProduct, models.DiscoveredLinks, error) {
	selection, err := parser.ParseSelection(htmlContent)
	if err != nil {
		log.Printf("Error parsing ASDA HTML: %v", err)
		return nil, models.DiscoveredLinks{}, err
	}

	asdaProductSchema := ParseAsdaProduct(selection)
	nutritionalFacts, err := ParseNutritionalValue(selection)
	if err != nil {
		log.Printf("Error parsing ASDA nutritional facts: %v", err)
		return nil, models.DiscoveredLinks{}, err
	}
	priceInfo := helpers.GetPriceInfo(selection)
	groceryProduct := SchemaProductToGroceryProduct(asdaProductSchema)
	grocerySize := helpers.GetProductSize(selection)
	groceryProduct.Nutrition = nutritionalFacts
	groceryProduct.Pricing = priceInfo
	groceryProduct.Size = grocerySize

	discoveredLinks := GetNavigationLinks(selection, interceptedJSON)

	return &groceryProduct, discoveredLinks, nil
}

func GetNavigationLinks(selection *goquery.Selection, breadCrumbJSON string) models.DiscoveredLinks {

	discoveredLinks := models.DiscoveredLinks{
		ProductURLs:  make([]string, 0),
		CategoryTree: make([]models.CategoryNode, 0),
	}

	selection.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")

		if exists && strings.Contains(href, "/product/") {
			discoveredLinks.ProductURLs = append(discoveredLinks.ProductURLs, href)
		}
	})

	discoveredLinks.CategoryTree = GetBreadCrumbs(breadCrumbJSON)
	return discoveredLinks
}

type BreadCrumbJSON struct {
	Data struct {
		Response    int `json:"response"`
		Breadcrumbs []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"breadcrumbs"`
		RedirectTo   string `json:"redirectTo"`
		CanonicalURL string `json:"canonical_url"`
	} `json:"data"`
}

func GetBreadCrumbs(breadcrumbJSON string) []models.CategoryNode {
	fmt.Println(breadcrumbJSON)
	var breadcrumbStruct BreadCrumbJSON
	err := json.Unmarshal([]byte(breadcrumbJSON), &breadcrumbStruct)
	if err != nil {
		log.Printf("Error parsing ASDA breadcrumbs: %v", err)
		return []models.CategoryNode{}
	}

	urlComponents := strings.Split(breadcrumbStruct.Data.RedirectTo, "/")
	if len(urlComponents) == 1 {
		log.Printf("Unable to separate breadcrumbs from URL: %s", breadcrumbStruct.Data.RedirectTo)
		return []models.CategoryNode{}
	}

	breadCrumbNodes := make([]models.CategoryNode, 0)

	for nodePosition, breadcrumb := range breadcrumbStruct.Data.Breadcrumbs {
		node := models.CategoryNode{
			ID:   breadcrumb.ID,
			Name: breadcrumb.Name,
			URL:  GetBreadCrumbURL(urlComponents, nodePosition),
		}
		breadCrumbNodes = append(breadCrumbNodes, node)

	}

	return breadCrumbNodes
}

func GetBreadCrumbURL(components []string, nodePosition int) string {
	builder := strings.Builder{}
	i := 1
	nodePosition = nodePosition + 1
	for _ = range nodePosition {
		builder.WriteString(fmt.Sprintf("/%s", components[i]))
		if i < len(components) {
			i++
		} else {
			break
		}

	}

	return builder.String()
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

type Offers struct {
	PriceCurrency string  `json:"priceCurrency"`
	Price         float64 `json:"price"`
	Availability  string  `json:"availability"` // "https://schema.org/InStock"
}

type Brand struct {
	Name string `json:"name"`
}
type SchemaProduct struct {
	Name        string `json:"name"`
	Image       string `json:"image"`
	Description string `json:"description"`
	Brand       Brand  `json:"brand"`
	Offers      Offers `json:"offers"`
}

func ParseAsdaProduct(selection *goquery.Selection) SchemaProduct {
	jsonld := parser.ExtractJSONLD(selection, "Product")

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

func ParseNutritionalValue(selection *goquery.Selection) (models.NutritionalFacts, error) {
	nutritionalFacts := models.NutritionalFacts{
		CustomAttributes: make(map[string]string),
	}
	if selection == nil {
		return nutritionalFacts, fmt.Errorf("html selection not found")
	}

	nutritionalTable := selection.Find("table.chakra-table").First()
	tableRows := nutritionalTable.Find("tbody tr")
	if tableRows.Length() == 0 {
		tableRows = selection.Find("tbody tr")
	}
	if tableRows.Length() == 0 {
		tableRows = selection.Find("tr")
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

		label := NormalizeCellText(cells.First().Text())
		value := NormalizeCellText(cells.Eq(1).Text())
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
			grams, err := GetFloatFromGrams(value)
			if err != nil {
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.TotalFatGrams = grams
		case fmt.Sprintf("%v", models.Carbohydrate):
			grams, err := GetFloatFromGrams(value)
			if err != nil {
				return models.NutritionalFacts{}, err
			}
			nutritionalFacts.CarbsGrams = grams
		case fmt.Sprintf("%v", models.Protein):
			grams, err := GetFloatFromGrams(value)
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

func NormalizeCellText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func GetFloatFromGrams(grams string) (float64, error) {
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
