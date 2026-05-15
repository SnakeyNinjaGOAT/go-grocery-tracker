package test

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser/parsers/asda"
)

type asdaMethodName string

const (
	asdaMethodExtractPID       asdaMethodName = "ExtractPID"
	asdaMethodParseAsdaProduct asdaMethodName = "parseAsdaProduct"
)

func failed[T any](t *testing.T, method asdaMethodName, got, want T) {
	t.Fatalf("%s() = %v, want %v", method, got, want)
}

func partialFailed[T any](t *testing.T, method asdaMethodName, got, want T) {
	logMsg := fmt.Sprintf("%s(): got: %#v want %#v", method, got, want)
	t.Fatal(logMsg)
}

func TestAsdaParser_ParseHtml(t *testing.T) {
	data, err := os.ReadFile("testdata/ASDA_BEEF_PATTY.html")
	if err != nil {
		t.Errorf("Error reading file: %s", "testdata/ASDA_BEEF_PATTY.html")
		log.Fatal(err)
	}

	htmlContent := string(data)
	parser := asda.Parser{}
	asdaProduct := parser.ParseHtml(htmlContent)

	if asdaProduct.Name != "Summer Grill by ASDA 4 Big Smash Burgers 390g" {
		t.Fatalf("ParseHtml() name = %q", asdaProduct.Name)
	}

	if asdaProduct.Nutrition.Calories != 272 {
		t.Fatalf("ParseHtml() calories = %d, want 272", asdaProduct.Nutrition.Calories)
	}

	if asdaProduct.Nutrition.TotalFatGrams != 20.0 {
		t.Fatalf("ParseHtml() total fat = %v, want 20", asdaProduct.Nutrition.TotalFatGrams)
	}

	if got := asdaProduct.Nutrition.CustomAttributes["Salt"]; got != "0.97g" {
		t.Fatalf("ParseHtml() salt = %q, want %q", got, "0.97g")
	}

	if asdaProduct.Size.SizeDisplay != "390g" {
		t.Fatalf("ParseHtml() size display = %q, want %q", asdaProduct.Size.SizeDisplay, "390g")
	}

	if asdaProduct.Size.NumericSize != 390 {
		t.Fatalf("ParseHtml() numeric size = %v, want 390", asdaProduct.Size.NumericSize)
	}

	if asdaProduct.Size.SizeUnit != "g" {
		t.Fatalf("ParseHtml() size unit = %q, want %q", asdaProduct.Size.SizeUnit, "g")
	}

	if asdaProduct.Pricing.Promo == nil {
		t.Fatal("ParseHtml() promo = nil")
	}

	if got := asdaProduct.Pricing.Promo.PromoText; got != "Any 3 for £12" {
		t.Fatalf("ParseHtml() promo text = %q, want %q", got, "Any 3 for £12")
	}

	writeData, err := json.Marshal(asdaProduct)
	if err != nil {
		t.Errorf("Error reading file: %s", "testdata/ASDA_BEEF_PATTY.html")
		log.Fatal(err)
	}

	err = os.WriteFile("testdata/ASDA_BEEF_PATTY_PROCESSED.json", writeData, 0644)
	if err != nil {
		t.Errorf("Error writing file: %s", "testdata/ASDA_BEEF_PATTY_PROCESSED.json")
		log.Fatal(err)
	}
}

func TestAsdaParser_ExtractPIDCorrectUrl(t *testing.T) {
	url := "https://www.asda.com/groceries/product/beef-burgers-bbq/summer-grill-by-asda-4-big-smash-burgers-390g/9341164"
	parser := asda.Parser{}
	got := parser.ExtractPID(url)
	want := "9341164"

	if got != want {
		failed(t, asdaMethodExtractPID, got, want)
	}
}

func TestAsdaParser_ExtractPIDIncorrectUrl(t *testing.T) {
	url := "https://www.asda.com/groceries/product/beef-burgers-bbq/summer-grill-by-asda-4-big-smash-burgers-390g"
	parser := asda.Parser{}
	got := parser.ExtractPID(url)
	want := ""

	if got != want {
		failed(t, asdaMethodExtractPID, got, want)
	}
}

func TestAsdaParser_parseAsdaProduct(t *testing.T) {
	scriptTag := `<script type="application/ld+json">{"@context":"https://schema.org/","@type":"Product","name":"Summer Grill by ASDA 4 Big Smash Burgers 390g","image":"https://asdagroceries.scene7.com/is/image/asdagroceries/5063717197147","description":"Buy Summer Grill by ASDA 4 Big Smash Burgers 390g online at ASDA Groceries. The same great price as in store, delivered to your door or click and collect from store.","brand":{"@type":"Brand","name":"Summer Grill by ASDA"},"offers":{"@type":"Offer","priceCurrency":"GBP","price":4.46,"availability":"https://schema.org/InStock"}}</script>`

	got := asda.ParseAsdaProduct(scriptTag)
	want := asda.SchemaProduct{
		Name:        "Summer Grill by ASDA 4 Big Smash Burgers 390g",
		Image:       "https://asdagroceries.scene7.com/is/image/asdagroceries/5063717197147",
		Description: "Buy Summer Grill by ASDA 4 Big Smash Burgers 390g online at ASDA Groceries. The same great price as in store, delivered to your door or click and collect from store.",
		Brand: struct {
			Name string `json:"name"`
		}{Name: "Summer Grill by ASDA"},
		Offers: struct {
			PriceCurrency string  `json:"priceCurrency"`
			Price         float64 `json:"price"`
			Availability  string  `json:"availability"`
		}{
			PriceCurrency: "GBP", Price: 4.46, Availability: "https://schema.org/InStock",
		},
	}

	compareAsdaSchemaProduct(t, got, want)
}

func compareAsdaSchemaProduct(t *testing.T, got, want asda.SchemaProduct) {
	nullProduct := asda.SchemaProduct{}
	if got == nullProduct {
		failed[asda.SchemaProduct](t, asdaMethodParseAsdaProduct, got, want)
	}

	if got.Name != want.Name {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Name, want.Name)
	}

	if got.Image != want.Image {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Image, want.Image)
	}

	if got.Description != want.Description {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Description, want.Description)
	}

	if got.Brand.Name != want.Brand.Name {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Brand.Name, want.Brand.Name)
	}

	if got.Offers.PriceCurrency != want.Offers.PriceCurrency {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Offers.PriceCurrency, want.Offers.PriceCurrency)
	}

	if got.Offers.Price != want.Offers.Price {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Offers.Price, want.Offers.Price)
	}

	if got.Offers.Availability != want.Offers.Availability {
		partialFailed(t, asdaMethodParseAsdaProduct, got.Offers.Availability, want.Offers.Availability)
	}

}

func TestAsdaParser_ParseNutritionalValue(t *testing.T) {
	html := `<thead class="css-v4ctlr">
   <tr class="css-0">
      <th class="css-1dydftu">Typical values</th>
      <th class="css-1dydftu">
         <p class="chakra-text css-1p1nmwo">(boiled) Per 100g</p>
      </th>
      <th class="css-1dydftu">
         <p class="chakra-text css-1p1nmwo">(boiled) Per 180g</p>
      </th>
      <th class="css-1dydftu">
         <p class="chakra-text css-1p1nmwo">†RI</p>
      </th>
   </tr>
</thead>
<tbody class="css-0">
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Energy kJ</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">667</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">1200</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">8400</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Energy kcal</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">157</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">283</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">2000</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Fat</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">&lt;0.5g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">0.7g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">70g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">of which saturates</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">&lt;0.1g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">0.2g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">20g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Carbohydrate</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">32g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">57g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">260g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">of which sugars</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">0.7g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">1.3g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">90g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Fibre</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">2.2g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">4.0g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Protein</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">5.8g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">10g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">50g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">Salt</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">0.02g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">0.04g</p>
      </td>
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">6g</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">†RI = Reference Intake</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">75g dry pasta typically produces 180g of cooked pasta</p>
      </td>
   </tr>
   <tr class="css-0">
      <td class="css-z4vfvu">
         <p class="chakra-text css-1p1nmwo">We suggest this product provides 40 servings</p>
      </td>
   </tr>
</tbody>
`

	nutritionalFacts, err := asda.ParseNutritionalValue(html)
	if err != nil {
		t.Fatalf("ParseNutritionalValue() unexpected error: %v", err)
	}

	if nutritionalFacts.Calories != 157 {
		t.Fatalf("ParseNutritionalValue() calories = %d, want 157", nutritionalFacts.Calories)
	}

	if nutritionalFacts.TotalFatGrams != 0.5 {
		t.Fatalf("ParseNutritionalValue() total fat = %v, want 0.5", nutritionalFacts.TotalFatGrams)
	}

	if nutritionalFacts.CarbsGrams != 32.0 {
		t.Fatalf("ParseNutritionalValue() carbs = %v, want 32", nutritionalFacts.CarbsGrams)
	}

	if nutritionalFacts.ProteinGrams != 5.8 {
		t.Fatalf("ParseNutritionalValue() protein = %v, want 5.8", nutritionalFacts.ProteinGrams)
	}

	if got := nutritionalFacts.CustomAttributes["of which saturates"]; got != "<0.1g" {
		t.Fatalf("ParseNutritionalValue() saturates = %q, want %q", got, "<0.1g")
	}

	if got := nutritionalFacts.CustomAttributes["Salt"]; got != "0.02g" {
		t.Fatalf("ParseNutritionalValue() salt = %q, want %q", got, "0.02g")
	}
}
