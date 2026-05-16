package helpers

import (
	"math"
	"testing"

	"github.com/PuerkitoBio/goquery"
	internalparser "github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

func TestGetPriceInfo(t *testing.T) {
	t.Run("bundle offer", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `
			<div data-locator="txt-pdp-product-price"><span>£4.46</span></div>
			<div data-locator="txt-pdp-product-price-per-kg">(£11.44/kg)</div>
			<a data-locator="lnk-product-offer" href="/groceries/promotion/any-3-for-12/10000740328">
				Any 3 for £12Any 3 for £12
			</a>
		`)

		got := GetPriceInfo(selection)

		requireFloatEqual(t, "GetPriceInfo() origin price", got.OriginPrice, 4.46)
		requireFloatEqual(t, "GetPriceInfo() breakdown price", got.BreakdownPrice, 11.44)

		if got.UnitOfMeasure != "kg" {
			t.Fatalf("GetPriceInfo() unit of measure = %q, want %q", got.UnitOfMeasure, "kg")
		}

		if !got.IsOnSale {
			t.Fatal("GetPriceInfo() expected on sale")
		}

		if got.Promo == nil {
			t.Fatal("GetPriceInfo() promo = nil")
		}

		if got.Promo.PromoText != "Any 3 for £12" {
			t.Fatalf("GetPriceInfo() promo text = %q, want %q", got.Promo.PromoText, "Any 3 for £12")
		}

		if !got.Promo.IsBundle {
			t.Fatal("GetPriceInfo() expected bundle promo")
		}

		if got.Promo.RequiredQuantity != 3 {
			t.Fatalf("GetPriceInfo() required quantity = %d, want 3", got.Promo.RequiredQuantity)
		}

		requireFloatEqual(t, "GetPriceInfo() bundle price", got.Promo.BundlePrice, 12)
		requireFloatEqual(t, "GetPriceInfo() unit price in bundle", got.Promo.UnitPriceInBundle, 4)
	})

	t.Run("promo price from two price children", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `
			<div data-locator="txt-pdp-product-price"><span>£4.80</span><span>£4.00</span></div>
			<div data-locator="txt-pdp-product-price-per-kg">(88.6p/100g)</div>
		`)

		got := GetPriceInfo(selection)

		requireFloatEqual(t, "GetPriceInfo() origin price", got.OriginPrice, 4.8)

		if got.Promo == nil {
			t.Fatal("GetPriceInfo() promo = nil")
		}

		requireFloatEqual(t, "GetPriceInfo() promo price", got.Promo.PromoPrice, 4)

		if !got.IsOnSale {
			t.Fatal("GetPriceInfo() expected on sale")
		}

		requireFloatEqual(t, "GetPriceInfo() breakdown price", got.BreakdownPrice, 0.886)

		if got.UnitOfMeasure != "100g" {
			t.Fatalf("GetPriceInfo() unit of measure = %q, want %q", got.UnitOfMeasure, "100g")
		}
	})

	t.Run("nil selection", func(t *testing.T) {
		got := GetPriceInfo(nil)
		if got != (models.PriceInfo{}) {
			t.Fatalf("GetPriceInfo() = %#v, want zero value", got)
		}
	})
}

func TestPopulatePriceInfo(t *testing.T) {
	t.Run("nil selection returns zero", func(t *testing.T) {
		got := populatePriceInfo(nil, &models.Promo{PromoText: "ignored"}, 1.23, "kg")
		if got != (models.PriceInfo{}) {
			t.Fatalf("populatePriceInfo() = %#v, want zero value", got)
		}
	})

	t.Run("creates promo when price block has promo price", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `<div data-locator="txt-pdp-product-price"><span>£4.80</span><span>£4.00</span></div>`)
		got := populatePriceInfo(selection, nil, 0, "")

		if got.Promo == nil {
			t.Fatal("populatePriceInfo() promo = nil")
		}

		requireFloatEqual(t, "populatePriceInfo() promo price", got.Promo.PromoPrice, 4)
	})
}

func TestGetBreakDownAndUnitOfMeasure(t *testing.T) {
	tests := []struct {
		name      string
		html      string
		wantPrice float64
		wantUnit  string
	}{
		{
			name:      "pounds format",
			html:      `<div data-locator="txt-pdp-product-price-per-kg">(£11.44/kg)</div>`,
			wantPrice: 11.44,
			wantUnit:  "kg",
		},
		{
			name:      "pence format",
			html:      `<div data-locator="txt-pdp-product-price-per-kg">(88.6p/100g)</div>`,
			wantPrice: 0.886,
			wantUnit:  "100g",
		},
		{
			name:      "invalid format",
			html:      `<div data-locator="txt-pdp-product-price-per-kg">£11.44 per kg</div>`,
			wantPrice: 0,
			wantUnit:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selection := mustParsePriceSelection(t, tt.html)
			gotPrice, gotUnit := getBreakDownAndUnitOfMeasure(selection)

			requireFloatEqual(t, "getBreakDownAndUnitOfMeasure() price", gotPrice, tt.wantPrice)

			if gotUnit != tt.wantUnit {
				t.Fatalf("getBreakDownAndUnitOfMeasure() unit = %q, want %q", gotUnit, tt.wantUnit)
			}
		})
	}

	gotPrice, gotUnit := getBreakDownAndUnitOfMeasure(nil)
	if gotPrice != 0 || gotUnit != "" {
		t.Fatalf("getBreakDownAndUnitOfMeasure(nil) = (%v, %q), want (0, %q)", gotPrice, gotUnit, "")
	}
}

func TestGetBreakDownPrice(t *testing.T) {
	requireFloatEqual(t, "getBreakDownPrice()", getBreakDownPrice("£11.44"), 11.44)
	requireFloatEqual(t, "getBreakDownPrice()", getBreakDownPrice("88.6p"), 0.886)
}

func TestGetPromoInfo(t *testing.T) {
	t.Run("rollback", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `<img alt="Rollback">`)
		got := GetPromoInfo(selection)

		if got == nil {
			t.Fatal("GetPromoInfo() promo = nil")
		}

		if got.PromoText != "Rollback" {
			t.Fatalf("GetPromoInfo() promo text = %q, want %q", got.PromoText, "Rollback")
		}

		if got.PromoLink != rollbackLink {
			t.Fatalf("GetPromoInfo() promo link = %q, want %q", got.PromoLink, rollbackLink)
		}

		if got.IsBundle {
			t.Fatal("GetPromoInfo() expected non-bundle rollback promo")
		}
	})

	t.Run("bundle offer", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `<a data-locator="lnk-product-offer" href="/promo">Any 3 for £12</a>`)
		got := GetPromoInfo(selection)

		if got == nil {
			t.Fatal("GetPromoInfo() promo = nil")
		}

		if !got.IsBundle {
			t.Fatal("GetPromoInfo() expected bundle promo")
		}

		if got.RequiredQuantity != 3 {
			t.Fatalf("GetPromoInfo() required quantity = %d, want 3", got.RequiredQuantity)
		}

		if math.Abs(got.BundlePrice-12) > 1e-9 || math.Abs(got.UnitPriceInBundle-4) > 1e-9 {
			t.Fatalf("GetPromoInfo() = %#v", got)
		}
	})

	t.Run("invalid bundle text", func(t *testing.T) {
		selection := mustParsePriceSelection(t, `<a data-locator="lnk-product-offer" href="/promo">multi buy</a>`)
		if got := GetPromoInfo(selection); got != nil {
			t.Fatalf("GetPromoInfo() = %#v, want nil", got)
		}
	})

	t.Run("nil selection", func(t *testing.T) {
		if got := GetPromoInfo(nil); got != nil {
			t.Fatalf("GetPromoInfo() = %#v, want nil", got)
		}
	})
}

func TestGetPromoText(t *testing.T) {
	selection := mustParsePriceSelection(t, `<a data-locator="lnk-product-offer"><span>  Any 3 for £12Any 3 for £12  </span></a>`)
	got := getPromoText(selection.Find("a"))

	if got != "Any 3 for £12" {
		t.Fatalf("getPromoText() = %q, want %q", got, "Any 3 for £12")
	}
}

func TestNormalizePromoText(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "collapse duplicate bundle text", text: "Any 3 for £12Any 3 for £12Any 3 for £12", want: "Any 3 for £12"},
		{name: "trim whitespace", text: "  Save 50p  ", want: "Save 50p"},
		{name: "empty input", text: "   ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizePromoText(tt.text); got != tt.want {
				t.Fatalf("normalizePromoText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCollapseRepeatedText(t *testing.T) {
	if got := collapseRepeatedText("DealDealDeal"); got != "Deal" {
		t.Fatalf("collapseRepeatedText() = %q, want %q", got, "Deal")
	}

	if got := collapseRepeatedText("Deal now"); got != "Deal now" {
		t.Fatalf("collapseRepeatedText() = %q, want %q", got, "Deal now")
	}
}

func TestExtractQuantityAndBundlePrice(t *testing.T) {
	t.Run("valid bundle", func(t *testing.T) {
		gotQty, gotPrice, err := extractQuantityAndBundlePrice("Any 3 for £12")
		if err != nil {
			t.Fatalf("extractQuantityAndBundlePrice() unexpected error: %v", err)
		}

		if gotQty != 3 {
			t.Fatalf("extractQuantityAndBundlePrice() quantity = %d, want 3", gotQty)
		}

		if math.Abs(gotPrice-12) > 1e-9 {
			t.Fatalf("extractQuantityAndBundlePrice() = (%d, %v), want (3, 12)", gotQty, gotPrice)
		}
	})

	t.Run("invalid text", func(t *testing.T) {
		_, _, err := extractQuantityAndBundlePrice("Offer available")
		if err == nil {
			t.Fatal("extractQuantityAndBundlePrice() expected error")
		}
	})

	t.Run("invalid numeric bundle price", func(t *testing.T) {
		_, _, err := extractQuantityAndBundlePrice("3 for £12.1.1")
		if err == nil {
			t.Fatal("extractQuantityAndBundlePrice() expected error")
		}
	})
}

func mustParsePriceSelection(t *testing.T, html string) *goquery.Selection {
	t.Helper()

	selection, err := internalparser.ParseSelection(html)
	if err != nil {
		t.Fatalf("ParseSelection() unexpected error: %v", err)
	}

	return selection
}

func requireFloatEqual(t *testing.T, label string, got, want float64) {
	t.Helper()

	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}
