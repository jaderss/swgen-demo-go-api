# Store API

A small store pricing API in Go, used as a demo target for swgen. Standard library only.

## Build and run

```sh
go test ./...
go run .
```

The API listens on port 8080, or on `PORT` when it is set.

## Endpoints

Every answer is JSON. Prices and amounts are in cents. Errors answer `{"error": "..."}`.

| Endpoint | Answer |
|---|---|
| `GET /health` | `{"status":"UP"}` |
| `GET /ready` | `{"ready":true}` |
| `GET /live` | `{"live":true}` |
| `GET /ping` | `{"status":"ok"}` |
| `GET /version` | `{"name":"swgen-demo-go-api","version":"1.0.0"}` |
| `GET /products?page=1&size=10&minPrice=1000&maxPrice=5000&sort=price` | `{"items":[...],"page":1,"size":10,"total":5}`. Pages start at 1, size goes from 1 to 50, and a page past the end has no items. Optional `minPrice` and `maxPrice` are non-negative whole numbers of cents; only products at or above `minPrice` and at or below `maxPrice` are included, and `total` counts those matches before pagination. Optional `sort=price` orders matches by ascending price before pagination; without `sort`, products remain in ascending ID order. Any supplied sort value other than `price`, including an empty value, answers 400. An empty or invalid `minPrice` or `maxPrice` value also answers 400 |
| `GET /products/count` | `{"count":5}` |
| `GET /products/{id}` | The product, or 404 when there is no product with that id |
| `POST /cart/quote` | Prices a cart such as `{"items":[{"productId":5,"quantity":1}],"coupon":"SAVE5"}` and answers `itemCount`, `subtotalCents`, `discountCents`, `taxCents` and `totalCents`. An empty cart, an unknown product, a quantity below 1 or an unknown coupon answers 422 |

## Pricing rules

1. The subtotal is the sum of price times quantity.
2. A subtotal of 100.00 or more gets 10% off.
3. A coupon then takes a fixed amount off: `SAVE5` is 5.00 and `SAVE10` is 10.00. The discount never goes past the subtotal.
4. Tax is 8% of the subtotal minus the discount, rounded half up to the cent.
5. The total is the subtotal minus the discount plus tax.
