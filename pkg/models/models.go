package models

type PriceInfo struct {
	OriginPrice   float64 `json:"original_price"`
	PromoPrice    float64 `json:"promo_price"`  // 0.00 if no active sale
	MemberPrice   float64 `json:"member_price"` // Requires loyalty card/login
	IsOnSale      bool    `json:"is_on_sale"`
	UnitOfMeasure string  `json:"unit_of_measure"` // e.g., "each", "per kg"
}

type NutritionalFacts struct {
	ServingSize      string            `json:"serving_size"`
	Calories         int               `json:"calories"`
	TotalFatGrams    float64           `json:"total_fat_g"`
	ProteinGrams     float64           `json:"protein_g"`
	CarbsGrams       float64           `json:"carbs_g"`
	CustomAttributes map[string]string `json:"custom_attributes"` // For vitamins, allergens, etc.
}

type GroceryProduct struct {
	SKU       string           `json:"sku"`
	Brand     string           `json:"brand"`
	Name      string           `json:"name"`
	Category  string           `json:"category"`
	Pricing   PriceInfo        `json:"pricing"`
	Nutrition NutritionalFacts `json:"nutrition"`
	ScrapedAt int64            `json:"scraped_at"` // Unix timestamp
}
