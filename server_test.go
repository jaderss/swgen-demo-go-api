package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(t *testing.T, method, target, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	return callWithCatalog(t, SampleCatalog(), method, target, body)
}

func callWithCatalog(t *testing.T, catalog *Catalog, method, target, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	NewServer(catalog).ServeHTTP(recorder, request)
	var decoded map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("%s %s answered a body that is not a JSON object: %q", method, target, recorder.Body.String())
	}
	return recorder, decoded
}

func TestHealth(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/health", "")
	if recorder.Code != http.StatusOK || body["status"] != "UP" {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}

func TestReady(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/ready", "")
	if recorder.Code != http.StatusOK || body["ready"] != true {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}

func TestLive(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/live", "")
	if recorder.Code != http.StatusOK || body["live"] != true {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("got Content-Type %q, want %q", got, "application/json")
	}
}

func TestPing(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/ping", "")
	if recorder.Code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}

func TestVersion(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/version", "")
	if recorder.Code != http.StatusOK || body["name"] != "swgen-demo-go-api" || body["version"] != "1.0.0" {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}

func TestGetProduct(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/products/2", "")
	if recorder.Code != http.StatusOK || body["name"] != "Fountain pen" || body["priceCents"] != 3200.0 {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}

func TestProductCount(t *testing.T) {
	recorder, body := call(t, http.MethodGet, "/products/count", "")
	if recorder.Code != http.StatusOK || body["count"] != 5.0 {
		t.Fatalf("got %d %v, want 200 and count 5", recorder.Code, body)
	}
}

func TestProductsRefusesPageZero(t *testing.T) {
	recorder, _ := call(t, http.MethodGet, "/products?page=0", "")
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", recorder.Code)
	}
}

func TestProductsSortByPricePreservesDefaultCatalogOrder(t *testing.T) {
	catalog := NewCatalog(
		Product{ID: 1, Name: "Three hundred", PriceCents: 300},
		Product{ID: 2, Name: "One hundred", PriceCents: 100},
		Product{ID: 3, Name: "Two hundred", PriceCents: 200},
		Product{ID: 4, Name: "Four hundred", PriceCents: 400},
	)
	tests := []struct {
		name   string
		target string
		want   []int
	}{
		{name: "default order", target: "/products", want: []int{1, 2, 3, 4}},
		{name: "price order", target: "/products?sort=price", want: []int{2, 3, 1, 4}},
		{name: "default order after sorting", target: "/products", want: []int{1, 2, 3, 4}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder, body := callWithCatalog(t, catalog, http.MethodGet, test.target, "")
			if recorder.Code != http.StatusOK {
				t.Fatalf("got status %d, want 200: %v", recorder.Code, body)
			}
			assertProductIDs(t, body, test.want...)
		})
	}
}

func TestProductsRejectsInvalidSort(t *testing.T) {
	for _, target := range []string{
		"/products?sort=",
		"/products?sort=id",
		"/products?sort=Price",
		"/products?sort=price&sort=price",
	} {
		t.Run(target, func(t *testing.T) {
			recorder, _ := call(t, http.MethodGet, target, "")
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want 400", recorder.Code)
			}
		})
	}
}

func TestProductsSortByPriceWithMaxPriceBeforePagination(t *testing.T) {
	catalog := NewCatalog(
		Product{ID: 1, Name: "Three hundred", PriceCents: 300},
		Product{ID: 2, Name: "One hundred", PriceCents: 100},
		Product{ID: 3, Name: "Two hundred", PriceCents: 200},
		Product{ID: 4, Name: "Four hundred", PriceCents: 400},
	)
	recorder, body := callWithCatalog(t, catalog, http.MethodGet, "/products?sort=price&maxPrice=300&page=2&size=1", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %v", recorder.Code, body)
	}
	if body["total"] != 3.0 {
		t.Fatalf("got total %v, want 3", body["total"])
	}
	assertProductIDs(t, body, 3)
}

func assertProductIDs(t *testing.T, body map[string]any, want ...int) {
	t.Helper()
	items, ok := body["items"].([]any)
	if !ok || len(items) != len(want) {
		t.Fatalf("got items %v, want product IDs %v", body["items"], want)
	}
	for i, item := range items {
		product, ok := item.(map[string]any)
		if !ok || product["id"] != float64(want[i]) {
			t.Fatalf("got item %v at index %d, want product ID %d", item, i, want[i])
		}
	}
}

func TestProductsFiltersMaxPriceBeforePagination(t *testing.T) {
	catalog := NewCatalog(
		Product{ID: 1, Name: "Notebook", PriceCents: 450},
		Product{ID: 2, Name: "Backpack", PriceCents: 7550},
		Product{ID: 3, Name: "Desk lamp", PriceCents: 3200},
		Product{ID: 4, Name: "Headphones", PriceCents: 4999},
	)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products?maxPrice=5000&page=2&size=1", nil)
	NewServer(catalog).ServeHTTP(recorder, request)
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("response body is not a JSON object: %q", recorder.Body.String())
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %v", recorder.Code, body)
	}
	if body["total"] != 3.0 {
		t.Fatalf("got total %v, want 3", body["total"])
	}
	items, ok := body["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("got items %v, want one product", body["items"])
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["id"] != 3.0 {
		t.Fatalf("got item %v, want product ID 3", items[0])
	}
}

func TestProductsFiltersMinPriceBeforeSortingAndPagination(t *testing.T) {
	catalog := NewCatalog(
		Product{ID: 1, Name: "One thousand", PriceCents: 1000},
		Product{ID: 2, Name: "Two thousand", PriceCents: 2000},
		Product{ID: 3, Name: "Fifteen hundred", PriceCents: 1500},
		Product{ID: 4, Name: "Three thousand", PriceCents: 3000},
	)
	recorder, body := callWithCatalog(t, catalog, http.MethodGet, "/products?minPrice=1000&maxPrice=2000&sort=price&page=2&size=1", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200: %v", recorder.Code, body)
	}
	if body["total"] != 3.0 {
		t.Fatalf("got total %v, want 3", body["total"])
	}
	assertProductIDs(t, body, 3)
}

func TestProductsRejectsInvalidMinPrice(t *testing.T) {
	for _, target := range []string{
		"/products?minPrice=",
		"/products?minPrice=-1",
		"/products?minPrice=1.5",
		"/products?minPrice=abc",
		"/products?minPrice=1000&minPrice=2000",
	} {
		t.Run(target, func(t *testing.T) {
			recorder, body := call(t, http.MethodGet, target, "")
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want 400", recorder.Code)
			}
			if body["error"] != "minPrice must be a whole number from 0" {
				t.Fatalf("got error %v, want minPrice validation error", body["error"])
			}
		})
	}
}

func TestProductsRejectsInvalidMaxPrice(t *testing.T) {
	for _, target := range []string{
		"/products?maxPrice=",
		"/products?maxPrice=-1",
		"/products?maxPrice=1.5",
		"/products?maxPrice=abc",
	} {
		t.Run(target, func(t *testing.T) {
			recorder, _ := call(t, http.MethodGet, target, "")
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want 400", recorder.Code)
			}
		})
	}
}

func TestProductsSetsCacheControl(t *testing.T) {
	tests := []struct {
		name   string
		target string
		status int
	}{
		{name: "success", target: "/products", status: http.StatusOK},
		{name: "validation error", target: "/products?page=0", status: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder, _ := call(t, http.MethodGet, test.target, "")
			if recorder.Code != test.status {
				t.Fatalf("got status %d, want %d", recorder.Code, test.status)
			}
			if got := recorder.Header().Get("Cache-Control"); got != "public, max-age=60" {
				t.Fatalf("got Cache-Control %q, want %q", got, "public, max-age=60")
			}
		})
	}
}

func TestQuoteAnswersEveryAmount(t *testing.T) {
	recorder, body := call(t, http.MethodPost, "/cart/quote", `{"items":[{"productId":1,"quantity":2}]}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
	for _, key := range []string{"subtotalCents", "discountCents", "taxCents", "totalCents"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("the quote has no %s: %v", key, body)
		}
	}
	if got, ok := body["itemCount"].(float64); !ok || got != 2 {
		t.Fatalf("got itemCount %v, want 2", body["itemCount"])
	}
}

func TestQuoteRefusesAnUnknownProduct(t *testing.T) {
	recorder, body := call(t, http.MethodPost, "/cart/quote", `{"items":[{"productId":42,"quantity":1}]}`)
	if recorder.Code != http.StatusUnprocessableEntity || body["error"] != "product 42 does not exist" {
		t.Fatalf("got %d %v", recorder.Code, body)
	}
}
