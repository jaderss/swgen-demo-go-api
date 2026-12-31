package main

import "sort"

// Product is an item the store sells. Prices are in cents.
type Product struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	PriceCents int64  `json:"priceCents"`
}

// Catalog holds the products in memory, ordered by ID.
type Catalog struct {
	products []Product
}

// NewCatalog returns a catalog with the given products sorted by ID.
func NewCatalog(products ...Product) *Catalog {
	sorted := append([]Product(nil), products...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	return &Catalog{products: sorted}
}

// SampleCatalog is the catalog the server starts with.
func SampleCatalog() *Catalog {
	return NewCatalog(
		Product{ID: 1, Name: "Notebook", PriceCents: 450},
		Product{ID: 2, Name: "Fountain pen", PriceCents: 3200},
		Product{ID: 3, Name: "Desk lamp", PriceCents: 4999},
		Product{ID: 4, Name: "Backpack", PriceCents: 7550},
		Product{ID: 5, Name: "Headphones", PriceCents: 12900},
	)
}

// Find returns the product with the given ID.
func (c *Catalog) Find(id int) (Product, bool) {
	for _, p := range c.products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

// Page returns one page of products. Pages start at 1.
func (c *Catalog) Page(page, size int) []Product {
	start := (page - 1) * size
	if start >= len(c.products) {
		return []Product{}
	}
	end := min(start+size, len(c.products))
	return c.products[start:end]
}

// FilterByMaxPrice returns a catalog containing products priced at or below maxPrice.
func (c *Catalog) FilterByMaxPrice(maxPrice int64) *Catalog {
	filtered := make([]Product, 0, len(c.products))
	for _, product := range c.products {
		if product.PriceCents <= maxPrice {
			filtered = append(filtered, product)
		}
	}
	return &Catalog{products: filtered}
}

// FilterByMinPrice returns a catalog containing products priced at or above minPrice.
func (c *Catalog) FilterByMinPrice(minPrice int64) *Catalog {
	filtered := make([]Product, 0, len(c.products))
	for _, product := range c.products {
		if product.PriceCents >= minPrice {
			filtered = append(filtered, product)
		}
	}
	return &Catalog{products: filtered}
}

// SortByPriceCents returns a catalog ordered by ascending price without changing the original.
func (c *Catalog) SortByPriceCents() *Catalog {
	sorted := append([]Product(nil), c.products...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].PriceCents < sorted[j].PriceCents
	})
	return &Catalog{products: sorted}
}

// Len is the number of products.
func (c *Catalog) Len() int {
	return len(c.products)
}
