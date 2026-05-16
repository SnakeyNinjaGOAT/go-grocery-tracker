package asda

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
	internalparser "github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

func TestParserParseHTMLFixture(t *testing.T) {
	htmlContent := readTestFile(t, filepath.Join("test", "testdata", "ASDA_BEEF_PATTY.html"))
	interceptedJSON := readTestFile(t, filepath.Join("test", "testdata", "ASDA_BEEF_PATTY_INTERCEPTED.json"))

	parser := Parser{}
	product, discoveredLinks, err := parser.ParseHTML(htmlContent, interceptedJSON)
	if err != nil {
		t.Fatalf("ParseHTML() unexpected error: %v", err)
	}

	if product == nil {
		t.Fatal("ParseHTML() product = nil")
	}

	if product.Brand != "Summer Grill by ASDA" {
		t.Fatalf("ParseHTML() brand = %q, want %q", product.Brand, "Summer Grill by ASDA")
	}

	if product.Name != "Summer Grill by ASDA 4 Big Smash Burgers 390g" {
		t.Fatalf("ParseHTML() name = %q, want %q", product.Name, "Summer Grill by ASDA 4 Big Smash Burgers 390g")
	}

	if product.Description == "" {
		t.Fatal("ParseHTML() description is empty")
	}

	requireFloatEqual(t, "ParseHTML() origin price", product.Pricing.OriginPrice, 4.46)
	requireFloatEqual(t, "ParseHTML() breakdown price", product.Pricing.BreakdownPrice, 11.44)

	if product.Pricing.UnitOfMeasure != "kg" {
		t.Fatalf("ParseHTML() unit of measure = %q, want %q", product.Pricing.UnitOfMeasure, "kg")
	}

	if !product.Pricing.IsOnSale {
		t.Fatal("ParseHTML() expected product to be on sale")
	}

	if product.Pricing.Promo == nil {
		t.Fatal("ParseHTML() promo = nil")
	}

	if product.Pricing.Promo.PromoText != "Any 3 for £12" {
		t.Fatalf("ParseHTML() promo text = %q, want %q", product.Pricing.Promo.PromoText, "Any 3 for £12")
	}

	if !product.Pricing.Promo.IsBundle {
		t.Fatal("ParseHTML() expected bundle promo")
	}

	if product.Pricing.Promo.RequiredQuantity != 3 {
		t.Fatalf("ParseHTML() required quantity = %d, want 3", product.Pricing.Promo.RequiredQuantity)
	}

	requireFloatEqual(t, "ParseHTML() bundle price", product.Pricing.Promo.BundlePrice, 12)
	requireFloatEqual(t, "ParseHTML() unit price in bundle", product.Pricing.Promo.UnitPriceInBundle, 4)

	if product.Nutrition.Calories != 272 {
		t.Fatalf("ParseHTML() calories = %d, want 272", product.Nutrition.Calories)
	}

	requireFloatEqual(t, "ParseHTML() total fat", product.Nutrition.TotalFatGrams, 20)
	requireFloatEqual(t, "ParseHTML() carbs", product.Nutrition.CarbsGrams, 7.9)
	requireFloatEqual(t, "ParseHTML() protein", product.Nutrition.ProteinGrams, 14)

	if got := product.Nutrition.CustomAttributes["Salt"]; got != "0.97g" {
		t.Fatalf("ParseHTML() salt = %q, want %q", got, "0.97g")
	}

	if got := product.Nutrition.CustomAttributes["Energy kJ"]; got != "1131" {
		t.Fatalf("ParseHTML() energy kJ = %q, want %q", got, "1131")
	}

	if product.Size.SizeDisplay != "390g" {
		t.Fatalf("ParseHTML() size display = %q, want %q", product.Size.SizeDisplay, "390g")
	}

	requireFloatEqual(t, "ParseHTML() numeric size", product.Size.NumericSize, 390)

	if product.Size.SizeUnit != "g" {
		t.Fatalf("ParseHTML() size unit = %q, want %q", product.Size.SizeUnit, "g")
	}

	if len(discoveredLinks.ProductURLs) < 3 {
		t.Fatalf("ParseHTML() discovered %d product urls, want at least 3", len(discoveredLinks.ProductURLs))
	}

	if !containsString(discoveredLinks.ProductURLs, "/groceries/product/beef-burgers-bbq/finnebrogue-guinness-2-premium-beef-burgers-340g/9347352") {
		t.Fatalf("ParseHTML() missing expected product urls: %#v", discoveredLinks.ProductURLs)
	}

	wantCategoryTree := []models.CategoryNode{
		{ID: "1215135760597", Name: "Meat, Poultry & Fish", URL: "/meat-poultry-fish"},
		{ID: "910000975206", Name: "Meat & Poultry", URL: "/meat-poultry-fish/meat-poultry"},
		{ID: "910000975528", Name: "Beef", URL: "/meat-poultry-fish/meat-poultry/beef"},
		{ID: "910000976918", Name: "Beef Burgers & BBQ", URL: "/meat-poultry-fish/meat-poultry/beef/beef-burgers-bbq"},
	}

	if !reflect.DeepEqual(discoveredLinks.CategoryTree, wantCategoryTree) {
		t.Fatalf("ParseHTML() category tree = %#v, want %#v", discoveredLinks.CategoryTree, wantCategoryTree)
	}
}

func TestParserParseHTMLErrorWhenNutritionalTableMissing(t *testing.T) {
	parser := Parser{}

	product, discoveredLinks, err := parser.ParseHTML(`<html><body><div>No nutrition here</div></body></html>`, `{}`)
	if err == nil {
		t.Fatal("ParseHTML() expected error")
	}

	if !strings.Contains(err.Error(), "nutritional table rows not found") {
		t.Fatalf("ParseHTML() error = %q", err.Error())
	}

	if product != nil {
		t.Fatalf("ParseHTML() product = %#v, want nil", product)
	}

	if !reflect.DeepEqual(discoveredLinks, models.DiscoveredLinks{}) {
		t.Fatalf("ParseHTML() discovered links = %#v, want zero value", discoveredLinks)
	}
}

func TestGetNavigationLinks(t *testing.T) {
	selection := mustParseSelection(t, `
		<html>
			<body>
				<a href="/groceries/product/meat/item-one/111">one</a>
				<a href="/groceries/product/meat/item-two/222">two</a>
				<a href="/groceries/cat/meat">category</a>
			</body>
		</html>
	`)

	got := GetNavigationLinks(selection, `{
		"data": {
			"breadcrumbs": [
				{"id":"1","name":"Fresh","url":"fresh"},
				{"id":"2","name":"Meat","url":"meat"}
			],
			"redirectTo": "/fresh/meat"
		}
	}`)

	want := models.DiscoveredLinks{
		ProductURLs: []string{
			"/groceries/product/meat/item-one/111",
			"/groceries/product/meat/item-two/222",
		},
		CategoryTree: []models.CategoryNode{
			{ID: "1", Name: "Fresh", URL: "/fresh"},
			{ID: "2", Name: "Meat", URL: "/fresh/meat"},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("getNavigationLinks() = %#v, want %#v", got, want)
	}
}

func TestGetBreadCrumbs(t *testing.T) {
	got := GetBreadCrumbs(`{
		"data": {
			"breadcrumbs": [
				{"id":"1","name":"Fresh","url":"fresh"},
				{"id":"2","name":"Meat","url":"meat"},
				{"id":"3","name":"Burgers","url":"burgers"}
			],
			"redirectTo": "/fresh/meat/burgers"
		}
	}`)

	want := []models.CategoryNode{
		{ID: "1", Name: "Fresh", URL: "/fresh"},
		{ID: "2", Name: "Meat", URL: "/fresh/meat"},
		{ID: "3", Name: "Burgers", URL: "/fresh/meat/burgers"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("getBreadCrumbs() = %#v, want %#v", got, want)
	}
}

func TestGetBreadCrumbsInvalidInput(t *testing.T) {
	t.Run("invalid json", func(t *testing.T) {
		got := GetBreadCrumbs(`not-json`)
		if len(got) != 0 {
			t.Fatalf("getBreadCrumbs() = %#v, want empty slice", got)
		}
	})

	t.Run("invalid redirect", func(t *testing.T) {
		got := GetBreadCrumbs(`{"data":{"breadcrumbs":[{"id":"1","name":"Fresh","url":"fresh"}],"redirectTo":""}}`)
		if len(got) != 0 {
			t.Fatalf("getBreadCrumbs() = %#v, want empty slice", got)
		}
	})
}

func TestGetBreadCrumbURL(t *testing.T) {
	components := []string{"", "fresh", "meat", "burgers"}

	if got := GetBreadCrumbURL(components, 0); got != "/fresh" {
		t.Fatalf("getBreadCrumbURL(..., 0) = %q, want %q", got, "/fresh")
	}

	if got := GetBreadCrumbURL(components, 2); got != "/fresh/meat/burgers" {
		t.Fatalf("getBreadCrumbURL(..., 2) = %q, want %q", got, "/fresh/meat/burgers")
	}
}

func TestParserExtractPID(t *testing.T) {
	parser := Parser{}

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "valid url",
			url:  "https://www.asda.com/groceries/product/beef-burgers-bbq/summer-grill-by-asda-4-big-smash-burgers-390g/9341164",
			want: "9341164",
		},
		{
			name: "missing pid",
			url:  "https://www.asda.com/groceries/product/beef-burgers-bbq/summer-grill-by-asda-4-big-smash-burgers-390g",
			want: "",
		},
		{
			name: "trailing slash",
			url:  "https://www.asda.com/groceries/product/item/9341164/",
			want: "",
		},
		{
			name: "non numeric",
			url:  "https://www.asda.com/groceries/product/item/not-a-pid",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parser.ExtractPID(tt.url); got != tt.want {
				t.Fatalf("ExtractPID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseAsdaProduct(t *testing.T) {
	selection := mustParseSelection(t, `
		<script type="application/ld+json">
			{"@context":"https://schema.org","@type":"Product","name":"Summer Grill by ASDA 4 Big Smash Burgers 390g","image":"https://asdagroceries.scene7.com/is/image/asdagroceries/5063717197147","description":"A burger product.","brand":{"name":"Summer Grill by ASDA"},"offers":{"priceCurrency":"GBP","price":4.46,"availability":"https://schema.org/InStock"}}
		</script>
	`)

	got := ParseAsdaProduct(selection)
	want := SchemaProduct{
		Name:        "Summer Grill by ASDA 4 Big Smash Burgers 390g",
		Image:       "https://asdagroceries.scene7.com/is/image/asdagroceries/5063717197147",
		Description: "A burger product.",
		Brand:       Brand{Name: "Summer Grill by ASDA"},
		Offers: Offers{
			PriceCurrency: "GBP",
			Price:         4.46,
			Availability:  "https://schema.org/InStock",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseAsdaProduct() = %#v, want %#v", got, want)
	}
}

func TestParseAsdaProductInvalidJSONLD(t *testing.T) {
	selection := mustParseSelection(t, `<script type="application/ld+json">{"@type":"Product","name":</script>`)

	got := ParseAsdaProduct(selection)
	if got != (SchemaProduct{}) {
		t.Fatalf("ParseAsdaProduct() = %#v, want zero value", got)
	}
}

func TestSchemaProductToGroceryProduct(t *testing.T) {
	before := time.Now().Unix()

	got := SchemaProductToGroceryProduct(SchemaProduct{
		Name:        "Product name",
		Description: "Product description",
		Brand:       Brand{Name: "ASDA"},
	})

	after := time.Now().Unix()

	if got.Brand != "ASDA" {
		t.Fatalf("SchemaProductToGroceryProduct() brand = %q, want %q", got.Brand, "ASDA")
	}

	if got.Name != "Product name" {
		t.Fatalf("SchemaProductToGroceryProduct() name = %q, want %q", got.Name, "Product name")
	}

	if got.Description != "Product description" {
		t.Fatalf("SchemaProductToGroceryProduct() description = %q, want %q", got.Description, "Product description")
	}

	if got.ScrapedAt < before || got.ScrapedAt > after {
		t.Fatalf("SchemaProductToGroceryProduct() scrapedAt = %d, want between %d and %d", got.ScrapedAt, before, after)
	}
}

func TestParseNutritionalValue(t *testing.T) {
	selection := mustParseSelection(t, `
		<table class="chakra-table">
			<tbody>
				<tr><td>Energy kcal</td><td>272</td></tr>
				<tr><td>Fat</td><td>20g</td></tr>
				<tr><td>Carbohydrate</td><td>7.9g</td></tr>
				<tr><td>Protein</td><td>14g</td></tr>
				<tr><td>Salt</td><td>0.97g</td></tr>
			</tbody>
		</table>
	`)

	got, err := ParseNutritionalValue(selection)
	if err != nil {
		t.Fatalf("ParseNutritionalValue() unexpected error: %v", err)
	}

	want := models.NutritionalFacts{
		Calories:      272,
		TotalFatGrams: 20,
		CarbsGrams:    7.9,
		ProteinGrams:  14,
		CustomAttributes: map[string]string{
			"Salt": "0.97g",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseNutritionalValue() = %#v, want %#v", got, want)
	}
}

func TestParseNutritionalValueFallsBackToGenericRows(t *testing.T) {
	selection := mustParseSelection(t, `
		<table>
			<tr><td>Energy kcal</td><td>101</td></tr>
			<tr><td>Fat</td><td>&lt;0.5g</td></tr>
		</table>
	`)

	got, err := ParseNutritionalValue(selection)
	if err != nil {
		t.Fatalf("ParseNutritionalValue() unexpected error: %v", err)
	}

	if got.Calories != 101 {
		t.Fatalf("ParseNutritionalValue() calories = %d, want 101", got.Calories)
	}

	requireFloatEqual(t, "ParseNutritionalValue() total fat", got.TotalFatGrams, 0.5)
}

func TestParseNutritionalValueErrors(t *testing.T) {
	t.Run("nil selection", func(t *testing.T) {
		_, err := ParseNutritionalValue(nil)
		if err == nil || !strings.Contains(err.Error(), "html selection not found") {
			t.Fatalf("ParseNutritionalValue() error = %v", err)
		}
	})

	t.Run("missing rows", func(t *testing.T) {
		selection := mustParseSelection(t, `<html><body><div>No table</div></body></html>`)
		_, err := ParseNutritionalValue(selection)
		if err == nil || !strings.Contains(err.Error(), "nutritional table rows not found") {
			t.Fatalf("ParseNutritionalValue() error = %v", err)
		}
	})

	t.Run("invalid calories", func(t *testing.T) {
		selection := mustParseSelection(t, `<table><tr><td>Energy kcal</td><td>NaN</td></tr></table>`)
		_, err := ParseNutritionalValue(selection)
		if err == nil {
			t.Fatal("ParseNutritionalValue() expected error")
		}
	})

	t.Run("invalid grams", func(t *testing.T) {
		selection := mustParseSelection(t, `<table><tr><td>Energy kcal</td><td>10</td></tr><tr><td>Fat</td><td>20</td></tr></table>`)
		_, err := ParseNutritionalValue(selection)
		if err == nil || !strings.Contains(err.Error(), "invalid grams string") {
			t.Fatalf("ParseNutritionalValue() error = %v", err)
		}
	})
}

func TestNormalizeCellText(t *testing.T) {
	got := NormalizeCellText(" \n  of   which   sugars \t ")
	if got != "of which sugars" {
		t.Fatalf("normalizeCellText() = %q, want %q", got, "of which sugars")
	}
}

func TestGetFloatFromGrams(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{name: "whole grams", input: "20g", want: 20},
		{name: "less than grams", input: "<0.5g", want: 0.5},
		{name: "approximate grams", input: "~1.2g", want: 1.2},
		{name: "missing suffix", input: "1.2", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetFloatFromGrams(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("getFloatFromGrams(%q) expected error", tt.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("getFloatFromGrams(%q) unexpected error: %v", tt.input, err)
			}

			requireFloatEqual(t, "getFloatFromGrams()", got, tt.want)
		})
	}
}

func requireFloatEqual(t *testing.T, label string, got, want float64) {
	t.Helper()

	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}

	return false
}

func mustParseSelection(t *testing.T, html string) *goquery.Selection {
	t.Helper()

	selection, err := internalparser.ParseSelection(html)
	if err != nil {
		t.Fatalf("ParseSelection() unexpected error: %v", err)
	}

	return selection
}

func readTestFile(t *testing.T, relativePath string) string {
	t.Helper()

	data, err := os.ReadFile(relativePath)
	if err != nil {
		t.Fatalf("ReadFile(%q) unexpected error: %v", relativePath, err)
	}

	return string(data)
}
