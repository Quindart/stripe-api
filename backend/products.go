package main

import (
	"context"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PriceID     string  `json:"price_id"`
	Amount      int64   `json:"amount"`
	Currency    string  `json:"currency"`
	Interval    *string `json:"interval"`
}

// productDTO cần default_price đã expand (có currency). Không có giá thì không bán được, nên bỏ qua.
func productDTO(p *stripe.Product) (Product, bool) {
	pr := p.DefaultPrice
	if pr == nil || pr.ID == "" || pr.Currency == "" {
		return Product{}, false
	}
	d := Product{ID: p.ID, Name: p.Name, Description: p.Description, PriceID: pr.ID, Amount: pr.UnitAmount, Currency: string(pr.Currency)}
	if pr.Recurring != nil {
		d.Interval = ptr(string(pr.Recurring.Interval))
	}
	return d, true
}

// GET /api/products
func (a *App) listProducts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := &stripe.ProductListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.default_price")},
	}
	out := []Product{}
	for p, err := range a.stripe.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list products", err)
			return
		}
		if d, ok := productDTO(p); ok {
			out = append(out, d)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/products
func (a *App) createProduct(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params := &stripe.ProductCreateParams{
		Name: stripe.String(req.Name),
		DefaultPriceData: &stripe.ProductCreateDefaultPriceDataParams{
			Currency:   stripe.String("vnd"),
			UnitAmount: stripe.Int64(req.Amount),
		},
		Expand: []*string{stripe.String("default_price")},
	}
	if req.Description != "" {
		params.Description = stripe.String(req.Description)
	}
	if req.Interval != nil {
		params.DefaultPriceData.Recurring = &stripe.ProductCreateDefaultPriceDataRecurringParams{Interval: req.Interval}
	}
	p, err := a.stripe.V1Products.Create(r.Context(), params)
	if err != nil {
		writeStripeError(w, "create product", err)
		return
	}
	d, _ := productDTO(p)
	writeJSON(w, http.StatusCreated, d)
}

// DELETE /api/products/{id}: ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (a *App) archiveProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isID(id, "prod_") {
		writeError(w, http.StatusBadRequest, "product id không hợp lệ")
		return
	}
	if _, err := a.stripe.V1Products.Update(r.Context(), id, &stripe.ProductUpdateParams{Active: stripe.Bool(false)}); err != nil {
		writeStripeError(w, "archive product", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// productNames lấy tên sản phẩm theo id (dùng cho subscription, tránh expand quá 4 cấp).
func (a *App) productNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}
	params := &stripe.ProductListParams{ListParams: listLimit(100), IDs: stripe.StringSlice(ids)}
	for p, err := range a.stripe.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, err
		}
		names[p.ID] = p.Name
	}
	return names, nil
}
