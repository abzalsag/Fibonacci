package scraper

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"strings"
	"time"
)

type MockStore struct {
	Slug string
}

type MockProduct struct {
	Title        string
	Brand        string
	Model        string
	CategorySlug string
	Description  string
	ImageURL     string
	BasePrice    float64
}

type MockGenerator struct {
	random   *rand.Rand
	stores   []MockStore
	products []MockProduct
}

func NewMockGenerator() *MockGenerator {
	return &MockGenerator{
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
		stores: []MockStore{
			{Slug: "kaspi"},
			{Slug: "technodom"},
			{Slug: "sulpak"},
			{Slug: "mechta"},
			{Slug: "halyk-market"},
			{Slug: "freedom-market"},
			{Slug: "forte-market"},
			{Slug: "wildberries"},
			{Slug: "ozon"},
			{Slug: "satu"},
			{Slug: "flip"},
			{Slug: "teez"},
			{Slug: "olx"},
		},
		products: []MockProduct{
			{
				Title:        "iPhone 16 128GB",
				Brand:        "Apple",
				Model:        "iPhone 16",
				CategorySlug: "smartphones",
				Description:  "iPhone 16 128GB - Apple",
				BasePrice:    420000,
			},
			{
				Title:        "iPhone 16 Pro 256GB",
				Brand:        "Apple",
				Model:        "iPhone 16 Pro",
				CategorySlug: "smartphones",
				Description:  "iPhone 16 Pro 256GB - Apple",
				BasePrice:    580000,
			},
			{
				Title:        "iPhone 16 Pro Max 512GB",
				Brand:        "Apple",
				Model:        "iPhone 16 Pro Max",
				CategorySlug: "smartphones",
				Description:  "iPhone 16 Pro Max 512GB - Apple",
				BasePrice:    750000,
			},
			{
				Title:        "iPhone 15 128GB",
				Brand:        "Apple",
				Model:        "iPhone 15",
				CategorySlug: "smartphones",
				Description:  "iPhone 15 128GB - Apple",
				BasePrice:    350000,
			},
			{
				Title:        "Samsung Galaxy S25 256GB",
				Brand:        "Samsung",
				Model:        "Galaxy S25",
				CategorySlug: "smartphones",
				Description:  "Samsung Galaxy S25 256GB - Samsung",
				BasePrice:    390000,
			},
			{
				Title:        "Samsung Galaxy S25 Ultra 512GB",
				Brand:        "Samsung",
				Model:        "Galaxy S25 Ultra",
				CategorySlug: "smartphones",
				Description:  "Samsung Galaxy S25 Ultra 512GB - Samsung",
				BasePrice:    650000,
			},
			{
				Title:        "Samsung Galaxy A56 256GB",
				Brand:        "Samsung",
				Model:        "Galaxy A56",
				CategorySlug: "smartphones",
				Description:  "Samsung Galaxy A56 256GB - Samsung",
				BasePrice:    190000,
			},
			{
				Title:        "Xiaomi 14T 256GB",
				Brand:        "Xiaomi",
				Model:        "Xiaomi 14T",
				CategorySlug: "smartphones",
				Description:  "Xiaomi 14T 256GB - Xiaomi",
				BasePrice:    210000,
			},
			{
				Title:        "Xiaomi Redmi Note 14 Pro",
				Brand:        "Xiaomi",
				Model:        "Redmi Note 14 Pro",
				CategorySlug: "smartphones",
				Description:  "Xiaomi Redmi Note 14 Pro - Xiaomi",
				BasePrice:    145000,
			},
			{
				Title:        "Google Pixel 9 128GB",
				Brand:        "Google",
				Model:        "Pixel 9",
				CategorySlug: "smartphones",
				Description:  "Google Pixel 9 128GB - Google",
				BasePrice:    330000,
			},
			{
				Title:        "MacBook Air M4 256GB",
				Brand:        "Apple",
				Model:        "MacBook Air M4",
				CategorySlug: "computers",
				Description:  "MacBook Air M4 256GB - Apple",
				BasePrice:    650000,
			},
			{
				Title:        "MacBook Pro M4 512GB",
				Brand:        "Apple",
				Model:        "MacBook Pro M4",
				CategorySlug: "computers",
				Description:  "MacBook Pro M4 512GB - Apple",
				BasePrice:    1050000,
			},
			{
				Title:        "Lenovo IdeaPad Slim 5",
				Brand:        "Lenovo",
				Model:        "IdeaPad Slim 5",
				CategorySlug: "computers",
				Description:  "Lenovo IdeaPad Slim 5 - Lenovo",
				BasePrice:    350000,
			},
			{
				Title:        "Lenovo Legion 5",
				Brand:        "Lenovo",
				Model:        "Legion 5",
				CategorySlug: "computers",
				Description:  "Lenovo Legion 5 - Lenovo",
				BasePrice:    620000,
			},
			{
				Title:        "ASUS TUF Gaming A15",
				Brand:        "ASUS",
				Model:        "TUF Gaming A15",
				CategorySlug: "computers",
				Description:  "ASUS TUF Gaming A15 - ASUS",
				BasePrice:    550000,
			},
			{
				Title:        "ASUS Zenbook 14 OLED",
				Brand:        "ASUS",
				Model:        "Zenbook 14",
				CategorySlug: "computers",
				Description:  "ASUS Zenbook 14 OLED - ASUS",
				BasePrice:    490000,
			},
			{
				Title:        "HP Pavilion 15",
				Brand:        "HP",
				Model:        "Pavilion 15",
				CategorySlug: "computers",
				Description:  "HP Pavilion 15 - HP",
				BasePrice:    330000,
			},
			{
				Title:        "Acer Nitro V15",
				Brand:        "Acer",
				Model:        "Nitro V15",
				CategorySlug: "computers",
				Description:  "Acer Nitro V15 - Acer",
				BasePrice:    470000,
			},
			{
				Title:        "Dell Inspiron 15",
				Brand:        "Dell",
				Model:        "Inspiron 15",
				CategorySlug: "computers",
				Description:  "Dell Inspiron 15 - Dell",
				BasePrice:    390000,
			},
			{
				Title:        "MSI Katana 15",
				Brand:        "MSI",
				Model:        "Katana 15",
				CategorySlug: "computers",
				Description:  "MSI Katana 15 - MSI",
				BasePrice:    590000,
			},
			{
				Title:        "Sony WH-1000XM5",
				Brand:        "Sony",
				Model:        "WH-1000XM5",
				CategorySlug: "electronics",
				Description:  "Sony WH-1000XM5 - Sony",
				BasePrice:    145000,
			},
			{
				Title:        "Apple AirPods Pro 2",
				Brand:        "Apple",
				Model:        "AirPods Pro 2",
				CategorySlug: "electronics",
				Description:  "Apple AirPods Pro 2 - Apple",
				BasePrice:    125000,
			},
			{
				Title:        "Samsung Galaxy Buds3 Pro",
				Brand:        "Samsung",
				Model:        "Galaxy Buds3 Pro",
				CategorySlug: "electronics",
				Description:  "Samsung Galaxy Buds3 Pro - Samsung",
				BasePrice:    95000,
			},
			{
				Title:        "JBL Tune 770NC",
				Brand:        "JBL",
				Model:        "Tune 770NC",
				CategorySlug: "electronics",
				Description:  "JBL Tune 770NC - JBL",
				BasePrice:    42000,
			},
			{
				Title:        "Apple Watch Series 10",
				Brand:        "Apple",
				Model:        "Watch Series 10",
				CategorySlug: "electronics",
				Description:  "Apple Watch Series 10 - Apple",
				BasePrice:    210000,
			},
			{
				Title:        "Samsung Galaxy Watch 7",
				Brand:        "Samsung",
				Model:        "Galaxy Watch 7",
				CategorySlug: "electronics",
				Description:  "Samsung Galaxy Watch 7 - Samsung",
				BasePrice:    115000,
			},
			{
				Title:        "Xiaomi Smart Band 9",
				Brand:        "Xiaomi",
				Model:        "Smart Band 9",
				CategorySlug: "electronics",
				Description:  "Xiaomi Smart Band 9 - Xiaomi",
				BasePrice:    22000,
			},
			{
				Title:        "Sony PlayStation 5 Slim",
				Brand:        "Sony",
				Model:        "PlayStation 5 Slim",
				CategorySlug: "electronics",
				Description:  "Sony PlayStation 5 Slim - Sony",
				BasePrice:    280000,
			},
			{
				Title:        "Xbox Series X",
				Brand:        "Microsoft",
				Model:        "Xbox Series X",
				CategorySlug: "electronics",
				Description:  "Xbox Series X - Microsoft",
				BasePrice:    290000,
			},
			{
				Title:        "Nintendo Switch OLED",
				Brand:        "Nintendo",
				Model:        "Switch OLED",
				CategorySlug: "electronics",
				Description:  "Nintendo Switch OLED - Nintendo",
				BasePrice:    165000,
			},
			{
				Title:        "Xiaomi Robot Vacuum S10",
				Brand:        "Xiaomi",
				Model:        "Robot Vacuum S10",
				CategorySlug: "home-appliances",
				Description:  "Xiaomi Robot Vacuum S10 - Xiaomi",
				BasePrice:    110000,
			},
			{
				Title:        "Dyson V15 Detect",
				Brand:        "Dyson",
				Model:        "V15 Detect",
				CategorySlug: "home-appliances",
				Description:  "Dyson V15 Detect - Dyson",
				BasePrice:    330000,
			},
			{
				Title:        "Samsung Bespoke Refrigerator",
				Brand:        "Samsung",
				Model:        "Bespoke Refrigerator",
				CategorySlug: "home-appliances",
				Description:  "Samsung Bespoke Refrigerator - Samsung",
				BasePrice:    520000,
			},
			{
				Title:        "LG OLED C4 55 inch",
				Brand:        "LG",
				Model:        "OLED C4",
				CategorySlug: "home-appliances",
				Description:  "LG OLED C4 55 inch - LG",
				BasePrice:    850000,
			},
			{
				Title:        "Bosch Serie 4 Washing Machine",
				Brand:        "Bosch",
				Model:        "Serie 4",
				CategorySlug: "home-appliances",
				Description:  "Bosch Serie 4 Washing Machine - Bosch",
				BasePrice:    310000,
			},
			{
				Title:        "Philips Airfryer XXL",
				Brand:        "Philips",
				Model:        "Airfryer XXL",
				CategorySlug: "home-appliances",
				Description:  "Philips Airfryer XXL - Philips",
				BasePrice:    95000,
			},
			{
				Title:        "DeLonghi Magnifica S",
				Brand:        "DeLonghi",
				Model:        "Magnifica S",
				CategorySlug: "home-appliances",
				Description:  "DeLonghi Magnifica S - DeLonghi",
				BasePrice:    240000,
			},
			{
				Title:        "Tefal Easy Fry",
				Brand:        "Tefal",
				Model:        "Easy Fry",
				CategorySlug: "home-appliances",
				Description:  "Tefal Easy Fry - Tefal",
				BasePrice:    65000,
			},
			{
				Title:        "Samsung Microwave 23L",
				Brand:        "Samsung",
				Model:        "Microwave 23L",
				CategorySlug: "home-appliances",
				Description:  "Samsung Microwave 23L - Samsung",
				BasePrice:    55000,
			},
			{
				Title:        "Xiaomi Smart Air Purifier 4",
				Brand:        "Xiaomi",
				Model:        "Air Purifier 4",
				CategorySlug: "home-appliances",
				Description:  "Xiaomi Smart Air Purifier 4 - Xiaomi",
				BasePrice:    78000,
			},
			{
				Title:        "Nike Air Max 270",
				Brand:        "Nike",
				Model:        "Air Max 270",
				CategorySlug: "shoes",
				Description:  "Nike Air Max 270 - Nike",
				BasePrice:    65000,
			},
			{
				Title:        "Adidas Ultraboost 5",
				Brand:        "Adidas",
				Model:        "Ultraboost 5",
				CategorySlug: "shoes",
				Description:  "Adidas Ultraboost 5 - Adidas",
				BasePrice:    85000,
			},
			{
				Title:        "Puma RS-X",
				Brand:        "Puma",
				Model:        "RS-X",
				CategorySlug: "shoes",
				Description:  "Puma RS-X - Puma",
				BasePrice:    52000,
			},
			{
				Title:        "New Balance 574",
				Brand:        "New Balance",
				Model:        "574",
				CategorySlug: "shoes",
				Description:  "New Balance 574 - New Balance",
				BasePrice:    58000,
			},
			{
				Title:        "Nike Hoodie Club Fleece",
				Brand:        "Nike",
				Model:        "Club Fleece",
				CategorySlug: "clothing",
				Description:  "Nike Hoodie Club Fleece - Nike",
				BasePrice:    38000,
			},
			{
				Title:        "Adidas Essentials Tracksuit",
				Brand:        "Adidas",
				Model:        "Essentials Tracksuit",
				CategorySlug: "clothing",
				Description:  "Adidas Essentials Tracksuit - Adidas",
				BasePrice:    55000,
			},
			{
				Title:        "The North Face Jacket",
				Brand:        "The North Face",
				Model:        "Jacket",
				CategorySlug: "clothing",
				Description:  "The North Face Jacket - The North Face",
				BasePrice:    120000,
			},
			{
				Title:        "Xiaomi Electric Scooter 4",
				Brand:        "Xiaomi",
				Model:        "Electric Scooter 4",
				CategorySlug: "sports",
				Description:  "Xiaomi Electric Scooter 4 - Xiaomi",
				BasePrice:    220000,
			},
			{
				Title:        "Decathlon Domyos Dumbbells",
				Brand:        "Domyos",
				Model:        "Dumbbells",
				CategorySlug: "sports",
				Description:  "Decathlon Domyos Dumbbells - Domyos",
				BasePrice:    18000,
			},
			{
				Title:        "Yamaha F310 Acoustic Guitar",
				Brand:        "Yamaha",
				Model:        "F310",
				CategorySlug: "electronics",
				Description:  "Yamaha F310 Acoustic Guitar - Yamaha",
				BasePrice:    75000,
			},
		},
	}
}

func (g *MockGenerator) Generate(ctx context.Context) ([]FeedProduct, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	items := make([]FeedProduct, 0, len(g.stores)*len(g.products))

	for _, store := range g.stores {
		for _, product := range g.products {
			if (product.CategorySlug == "shoes" || product.CategorySlug == "clothing") &&
				(store.Slug == "technodom" || store.Slug == "sulpak" || store.Slug == "mechta") {
				continue
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			variation := 0.85 + g.random.Float64()*0.30
			price := product.BasePrice * variation
			price = float64(int64(price/100) * 100)

			productURL := fmt.Sprintf(
				"https://mock.fibonacci.local/%s/products/%s",
				store.Slug,
				url.PathEscape(strings.ToLower(strings.ReplaceAll(product.Model, " ", "-"))),
			)

			items = append(items, FeedProduct{
				StoreSlug:    store.Slug,
				CategorySlug: product.CategorySlug,
				Title:        product.Title,
				Brand:        product.Brand,
				Model:        product.Model,
				Description:  product.Description,
				Attributes: map[string]any{
					"source":    "mock",
					"generated": true,
				},
				Price:        price,
				Currency:     "KZT",
				ProductURL:   productURL,
				Availability: "in_stock",
			})
		}
	}

	return items, nil
}
