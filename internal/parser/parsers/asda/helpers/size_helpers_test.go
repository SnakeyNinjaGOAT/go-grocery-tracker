package helpers

import (
	"testing"

	"github.com/PuerkitoBio/goquery"
	internalparser "github.com/SnakeyNinjaGOAT/go-grocery-tracker/internal/parser"
	"github.com/SnakeyNinjaGOAT/go-grocery-tracker/pkg/models"
)

func TestGetProductSize(t *testing.T) {
	t.Run("reads size from selection", func(t *testing.T) {
		selection := mustParseSelection(t, `<p data-locator="txt-pdp-weight-size">390g</p>`)

		got := GetProductSize(selection)
		want := models.ProductSize{
			SizeDisplay: "390g",
			NumericSize: 390,
			SizeUnit:    "g",
		}

		if got != want {
			t.Fatalf("GetProductSize() = %#v, want %#v", got, want)
		}
	})

	t.Run("nil selection", func(t *testing.T) {
		got := GetProductSize(nil)
		if got != (models.ProductSize{}) {
			t.Fatalf("GetProductSize() = %#v, want zero value", got)
		}
	})

	t.Run("missing size element", func(t *testing.T) {
		selection := mustParseSelection(t, `<div>No size</div>`)
		got := GetProductSize(selection)
		if got != (models.ProductSize{}) {
			t.Fatalf("GetProductSize() = %#v, want zero value", got)
		}
	})
}

func TestGetProductSizeAndUnit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantSize float64
		wantUnit string
	}{
		{name: "grams", input: "390g", wantSize: 390, wantUnit: "g"},
		{name: "decimal litres", input: "1.5L", wantSize: 1.5, wantUnit: "L"},
		{name: "surrounding spaces", input: "  750 ml  ", wantSize: 750, wantUnit: "ml"},
		{name: "invalid text", input: "family pack", wantSize: 0, wantUnit: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSize, gotUnit := GetProductSizeAndUnit(tt.input)
			if gotSize != tt.wantSize {
				t.Fatalf("GetProductSizeAndUnit(%q) size = %v, want %v", tt.input, gotSize, tt.wantSize)
			}

			if gotUnit != tt.wantUnit {
				t.Fatalf("GetProductSizeAndUnit(%q) unit = %q, want %q", tt.input, gotUnit, tt.wantUnit)
			}
		})
	}
}

func mustParseSelection(t *testing.T, html string) *goquery.Selection {
	t.Helper()

	selection, err := internalparser.ParseSelection(html)
	if err != nil {
		t.Fatalf("ParseSelection() unexpected error: %v", err)
	}

	return selection
}
