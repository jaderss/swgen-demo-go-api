package main

import "fmt"

const (
	// Orders from this subtotal on get the volume discount.
	volumeDiscountThresholdCents = 10000
	volumeDiscountPercent        = 10
	taxPercent                   = 8
)

// Coupons take a fixed amount off after the volume discount.
var coupons = map[string]int64{
	"SAVE5":  500,
	"SAVE10": 1000,
}

// LineItem is one product and its quantity in a cart.
type LineItem struct {
	ProductID int `json:"productId"`
	Quantity  int `json:"quantity"`
}

// QuoteRequest is the body of POST /cart/quote.
type QuoteRequest struct {
	Items  []LineItem `json:"items"`
	Coupon string     `json:"coupon,omitempty"`
}

// Quote is the price breakdown of a cart, in cents.
type Quote struct {
	ItemCount     int   `json:"itemCount"`
	SubtotalCents int64 `json:"subtotalCents"`
	DiscountCents int64 `json:"discountCents"`
	TaxCents      int64 `json:"taxCents"`
	TotalCents    int64 `json:"totalCents"`
}

// ValidationError is a request the server understood but cannot price.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// PriceCart prices a cart: volume discount, then coupon, then tax on what is left.
func PriceCart(catalog *Catalog, req QuoteRequest) (Quote, error) {
	if len(req.Items) == 0 {
		return Quote{}, &ValidationError{"the cart is empty"}
	}
	var subtotal int64
	var itemCount int
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return Quote{}, &ValidationError{fmt.Sprintf("quantity for product %d must be at least 1", item.ProductID)}
		}
		product, ok := catalog.Find(item.ProductID)
		if !ok {
			return Quote{}, &ValidationError{fmt.Sprintf("product %d does not exist", item.ProductID)}
		}
		subtotal += product.PriceCents * int64(item.Quantity)
		itemCount += item.Quantity
	}

	var discount int64
	if subtotal >= volumeDiscountThresholdCents {
		discount = subtotal * volumeDiscountPercent / 100
	}
	if req.Coupon != "" {
		off, ok := coupons[req.Coupon]
		if !ok {
			return Quote{}, &ValidationError{fmt.Sprintf("coupon %q is not valid", req.Coupon)}
		}
		discount = min(discount+off, subtotal)
	}

	taxable := subtotal - discount
	tax := roundPercent(taxable, taxPercent)
	return Quote{
		ItemCount:     itemCount,
		SubtotalCents: subtotal,
		DiscountCents: discount,
		TaxCents:      tax,
		TotalCents:    taxable + tax,
	}, nil
}

// roundPercent returns percent of amount, rounded half up to the cent.
func roundPercent(amount, percent int64) int64 {
	return (amount*percent + 50) / 100
}
