package main

import (
	"errors"
	"testing"
)

func TestPageOne(t *testing.T) {
	catalog := SampleCatalog()
	assertIDs(t, catalog.Page(1, 2), 1, 2)
	assertIDs(t, catalog.Page(3, 2), 5)
	assertIDs(t, catalog.Page(4, 2))
}

func TestPriceCartBelowTheDiscount(t *testing.T) {
	quote, err := PriceCart(SampleCatalog(), QuoteRequest{Items: []LineItem{{ProductID: 1, Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	want := Quote{ItemCount: 2, SubtotalCents: 900, DiscountCents: 0, TaxCents: 72, TotalCents: 972}
	if quote != want {
		t.Fatalf("got %+v, want %+v", quote, want)
	}
}

func TestPriceCartWithVolumeDiscountAndCoupon(t *testing.T) {
	quote, err := PriceCart(SampleCatalog(), QuoteRequest{
		Items:  []LineItem{{ProductID: 5, Quantity: 1}, {ProductID: 1, Quantity: 1}},
		Coupon: "SAVE5",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := Quote{ItemCount: 2, SubtotalCents: 13350, DiscountCents: 1835, TaxCents: 921, TotalCents: 12436}
	if quote != want {
		t.Fatalf("got %+v, want %+v", quote, want)
	}
}

func TestPriceCartRefusesBadInput(t *testing.T) {
	cases := map[string]QuoteRequest{
		"empty cart":      {},
		"unknown product": {Items: []LineItem{{ProductID: 99, Quantity: 1}}},
		"unknown coupon":  {Items: []LineItem{{ProductID: 1, Quantity: 1}}, Coupon: "FREE"},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := PriceCart(SampleCatalog(), req)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("got %v, want a validation error", err)
			}
		})
	}
}

func assertIDs(t *testing.T, products []Product, ids ...int) {
	t.Helper()
	if len(products) != len(ids) {
		t.Fatalf("got %d products, want %d", len(products), len(ids))
	}
	for i, p := range products {
		if p.ID != ids[i] {
			t.Fatalf("product %d has id %d, want %d", i, p.ID, ids[i])
		}
	}
}
