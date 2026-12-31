package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

const maxPageSize = 50

// ProductPage is the body of GET /products.
type ProductPage struct {
	Items []Product `json:"items"`
	Page  int       `json:"page"`
	Size  int       `json:"size"`
	Total int       `json:"total"`
}

type errorBody struct {
	Error string `json:"error"`
}

// NewServer wires the routes over a catalog.
func NewServer(catalog *Catalog) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "UP"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ready": true})
	})
	mux.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"live": true})
	})
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"name": "swgen-demo-go-api", "version": "1.0.0"})
	})
	mux.HandleFunc("GET /products", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		page, err := queryInt(r, "page", 1)
		if err != nil || page < 1 {
			writeJSON(w, http.StatusBadRequest, errorBody{"page must be a whole number from 1"})
			return
		}
		size, err := queryInt(r, "size", 10)
		if err != nil || size < 1 || size > maxPageSize {
			writeJSON(w, http.StatusBadRequest, errorBody{fmt.Sprintf("size must be between 1 and %d", maxPageSize)})
			return
		}
		sortByPrice := false
		if values, supplied := r.URL.Query()["sort"]; supplied {
			if len(values) != 1 || values[0] != "price" {
				writeJSON(w, http.StatusBadRequest, errorBody{"sort must be price"})
				return
			}
			sortByPrice = true
		}
		products := catalog
		if values, supplied := r.URL.Query()["maxPrice"]; supplied {
			if len(values) != 1 || values[0] == "" {
				writeJSON(w, http.StatusBadRequest, errorBody{"maxPrice must be a whole number from 0"})
				return
			}
			maxPrice, err := strconv.ParseInt(values[0], 10, 64)
			if err != nil || maxPrice < 0 {
				writeJSON(w, http.StatusBadRequest, errorBody{"maxPrice must be a whole number from 0"})
				return
			}
			products = catalog.FilterByMaxPrice(maxPrice)
		}
		if values, supplied := r.URL.Query()["minPrice"]; supplied {
			if len(values) != 1 || values[0] == "" {
				writeJSON(w, http.StatusBadRequest, errorBody{"minPrice must be a whole number from 0"})
				return
			}
			minPrice, err := strconv.ParseInt(values[0], 10, 64)
			if err != nil || minPrice < 0 {
				writeJSON(w, http.StatusBadRequest, errorBody{"minPrice must be a whole number from 0"})
				return
			}
			products = products.FilterByMinPrice(minPrice)
		}
		if sortByPrice {
			products = products.SortByPriceCents()
		}
		writeJSON(w, http.StatusOK, ProductPage{Items: products.Page(page, size), Page: page, Size: size, Total: products.Len()})
	})
	mux.HandleFunc("GET /products/count", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]int{"count": catalog.Len()})
	})
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorBody{"product id must be a number"})
			return
		}
		product, ok := catalog.Find(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, errorBody{fmt.Sprintf("product %d not found", id)})
			return
		}
		writeJSON(w, http.StatusOK, product)
	})
	mux.HandleFunc("POST /cart/quote", func(w http.ResponseWriter, r *http.Request) {
		var req QuoteRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorBody{"the body must be a JSON cart"})
			return
		}
		quote, err := PriceCart(catalog, req)
		var invalid *ValidationError
		if errors.As(err, &invalid) {
			writeJSON(w, http.StatusUnprocessableEntity, errorBody{invalid.Message})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorBody{"could not price the cart"})
			return
		}
		writeJSON(w, http.StatusOK, quote)
	})
	return mux
}

func queryInt(r *http.Request, name string, fallback int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
