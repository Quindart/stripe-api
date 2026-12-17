package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func customerFromStripe(c *stripe.Customer) model.Customer {
	return model.Customer{ID: c.ID, Name: c.Name, Email: c.Email, Created: unixTime(c.Created)}
}

func (g *StripeGateway) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	out := []model.Customer{}
	for c, err := range g.c.V1Customers.List(ctx, &stripe.CustomerListParams{ListParams: listLimit(50)}).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		out = append(out, customerFromStripe(c))
	}
	return out, nil
}

func (g *StripeGateway) CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error) {
	params := &stripe.CustomerCreateParams{Email: stripe.String(req.Email)}
	if req.Name != "" {
		params.Name = stripe.String(req.Name)
	}
	c, err := g.c.V1Customers.Create(ctx, params)
	if err != nil {
		return model.Customer{}, external(err)
	}
	return customerFromStripe(c), nil
}
