package models

type PriceInfo struct {
	OriginPrice    float64 `json:"origin_price"`
	MemberPrice    float64 `json:"member_price,omitempty"` // $0.00 if no active loyalty card price
	IsOnSale       bool    `json:"is_on_sale"`
	UnitOfMeasure  string  `json:"unit_of_measure"`           // e.g., "per roll", "100g", "each"
	BreakdownPrice float64 `json:"breakdown_price,omitempty"` // Comparative pricing matrix index

	Promo *Promo `json:"promo,omitempty"`
}

type Promo struct {
	PromoPrice float64 `json:"promo_price,omitempty"`
	PromoText  string  `json:"promo_text,omitempty"` // Display string: "Any 3 for £12", "Save 50p"
	PromoLink  string  `json:"promo_link,omitempty"` // Full URL to bundle groupings

	// Bundle specific rules (Conditional multi-buys)
	IsBundle          bool    `json:"is_bundle"` // Set true if "3 for 12" style deal
	RequiredQuantity  int     `json:"required_quantity,omitempty"`
	BundlePrice       float64 `json:"bundle_price,omitempty"`
	UnitPriceInBundle float64 `json:"unit_price_in_bundle,omitempty"` // Calculated helper field (12.00 / 3 = 4.00)
}

type NutritionalFacts struct {
	ServingSize      string            `json:"serving_size,omitempty"`
	Calories         int16             `json:"calories"` // int16 is safe for maximum calorie metrics
	TotalFatGrams    float64           `json:"total_fat_g"`
	ProteinGrams     float64           `json:"protein_g"`
	CarbsGrams       float64           `json:"carbs_g"`
	CustomAttributes map[string]string `json:"custom_attributes,omitempty"` // For vitamins, allergens, etc.
}

type GroceryProduct struct {
	SKU         string           `json:"sku"`
	Brand       string           `json:"brand"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Category    string           `json:"category,omitempty"`
	Pricing     PriceInfo        `json:"pricing"`
	Nutrition   NutritionalFacts `json:"nutrition"`
	Size        ProductSize      `json:"size,omitempty"`
	ScrapedAt   int64            `json:"scraped_at"` // Unix timestamp
}

type ProductSize struct {
	SizeDisplay string  `json:"size_display"`
	NumericSize float64 `json:"numeric_size,omitempty"`
	SizeUnit    string  `json:"size_unit,omitempty"`
}

type NutritionLabel string

const (
	Energy       NutritionLabel = "Energy"
	Fat          NutritionLabel = "Fat"
	Carbohydrate NutritionLabel = "Carbohydrate"
	Protein      NutritionLabel = "Protein"
	Fibre        NutritionLabel = "Fibre"
	Salt         NutritionLabel = "Salt"
)

type DiscoveredLinks struct {
	ProductURLs  []string
	CategoryTree []CategoryNode
}

type CategoryNode struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}
