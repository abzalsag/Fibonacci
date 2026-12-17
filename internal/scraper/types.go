package scraper

type FeedProduct struct {
	StoreSlug    string         `json:"store_slug"`
	CategorySlug string         `json:"category_slug"`
	Title        string         `json:"title"`
	Brand        string         `json:"brand"`
	Model        string         `json:"model"`
	Description  string         `json:"description"`
	ImageURL     string         `json:"image_url"`
	Attributes   map[string]any `json:"attributes"`
	Price        float64        `json:"price"`
	Currency     string         `json:"currency"`
	ProductURL   string         `json:"product_url"`
	Availability string         `json:"availability"`
}

type OfferEvent struct {
	StoreSlug  string  `json:"store_slug"`
	Product    string  `json:"product"`
	Price      float64 `json:"price"`
	Currency   string  `json:"currency"`
	ProductURL string  `json:"product_url"`
}
