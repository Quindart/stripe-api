package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func (g *StripeGateway) CreateCheckoutSession(ctx context.Context, p model.SessionParams) (model.Session, error) {
	line := &stripe.CheckoutSessionCreateLineItemParams{Quantity: stripe.Int64(1)}
	if p.PriceID != "" {
		line.Price = stripe.String(p.PriceID)
	} else {
		line.PriceData = &stripe.CheckoutSessionCreateLineItemPriceDataParams{
			Currency:    stripe.String(model.CurrencyVND), // VND là zero-decimal: amount = số đồng
			UnitAmount:  stripe.Int64(p.Amount),
			ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(p.Name)},
		}
	}
	sess, err := g.c.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode:                stripe.String(p.Mode),
		Customer:            stripe.String(p.CustomerID),
		ClientReferenceID:   stripe.String(p.OrderID),
		Metadata:            map[string]string{"order_id": p.OrderID},
		AllowPromotionCodes: stripe.Bool(true),
		SuccessURL:          stripe.String(p.SuccessURL),
		CancelURL:           stripe.String(p.CancelURL),
		LineItems:           []*stripe.CheckoutSessionCreateLineItemParams{line},
	})
	if err != nil {
		return model.Session{}, external(err)
	}
	return model.Session{ID: sess.ID, URL: sess.URL}, nil
}
