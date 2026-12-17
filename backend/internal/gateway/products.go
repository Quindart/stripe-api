package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

// productFromStripe cần default_price đã expand (có currency). Không có giá thì không bán được, nên bỏ qua.
func productFromStripe(p *stripe.Product) (model.Product, bool) {
	pr := p.DefaultPrice
	if pr == nil || pr.ID == "" || pr.Currency == "" {
		return model.Product{}, false
	}
	d := model.Product{ID: p.ID, Name: p.Name, Description: p.Description, PriceID: pr.ID, Amount: pr.UnitAmount, Currency: string(pr.Currency)}
	if pr.Recurring != nil {
		d.Interval = ptr(string(pr.Recurring.Interval))
	}
	return d, true
}

func (g *StripeGateway) ListProducts(ctx context.Context) ([]model.Product, error) {
	params := &stripe.ProductListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.default_price")},
	}
	out := []model.Product{}
	for p, err := range g.c.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		if d, ok := productFromStripe(p); ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func (g *StripeGateway) GetProduct(ctx context.Context, id string) (model.Product, bool, error) {
	p, err := g.c.V1Products.Retrieve(ctx, id, &stripe.ProductRetrieveParams{
		Expand: []*string{stripe.String("default_price")},
	})
	if err != nil {
		return model.Product{}, false, external(err)
	}
	d, ok := productFromStripe(p)
	return d, ok && p.Active, nil
}

func (g *StripeGateway) CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error) {
	params := &stripe.ProductCreateParams{
		Name: stripe.String(req.Name),
		DefaultPriceData: &stripe.ProductCreateDefaultPriceDataParams{
			Currency:   stripe.String(model.CurrencyVND),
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
	p, err := g.c.V1Products.Create(ctx, params)
	if err != nil {
		return model.Product{}, external(err)
	}
	d, _ := productFromStripe(p)
	return d, nil
}

// ArchiveProduct ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (g *StripeGateway) ArchiveProduct(ctx context.Context, id string) error {
	if _, err := g.c.V1Products.Update(ctx, id, &stripe.ProductUpdateParams{Active: stripe.Bool(false)}); err != nil {
		return external(err)
	}
	return nil
}

// productNames lấy tên sản phẩm theo id (dùng cho subscription, tránh expand quá 4 cấp).
func (g *StripeGateway) productNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}
	params := &stripe.ProductListParams{ListParams: listLimit(100), IDs: stripe.StringSlice(ids)}
	for p, err := range g.c.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		names[p.ID] = p.Name
	}
	return names, nil
}
