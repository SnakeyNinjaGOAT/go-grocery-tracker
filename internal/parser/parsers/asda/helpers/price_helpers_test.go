package helpers

import "testing"

func TestGetProductSizeAndUnit(t *testing.T) {
	size, unit := GetProductSizeAndUnit("390g")

	if size != 390 {
		t.Fatalf("GetProductSizeAndUnit() size = %v, want 390", size)
	}

	if unit != "g" {
		t.Fatalf("GetProductSizeAndUnit() unit = %q, want %q", unit, "g")
	}
}

func TestNormalizePromoText(t *testing.T) {
	got := normalizePromoText("Any 3 for £12Any 3 for £12Any 3 for £12")

	if got != "Any 3 for £12" {
		t.Fatalf("normalizePromoText() = %q, want %q", got, "Any 3 for £12")
	}
}
