package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func paymentFromStripe(pi *stripe.PaymentIntent, refunds []*stripe.Refund) model.PaymentDetail {
	d := model.PaymentDetail{Status: string(pi.Status), Refunds: []model.Refund{}}
	if pi.LastPaymentError != nil && pi.LastPaymentError.Msg != "" {
		d.FailureMessage = ptr(pi.LastPaymentError.Msg)
	}
	if ch := pi.LatestCharge; ch != nil {
		d.AmountRefunded = ch.AmountRefunded
		if ch.ReceiptURL != "" {
			d.ReceiptURL = ptr(ch.ReceiptURL)
		}
		if ch.FailureMessage != "" {
			d.FailureMessage = ptr(ch.FailureMessage)
		}
		if pm := ch.PaymentMethodDetails; pm != nil && pm.Card != nil {
			d.CardBrand = ptr(string(pm.Card.Brand))
			d.CardLast4 = ptr(pm.Card.Last4)
		}
	}
	for _, rf := range refunds {
		d.Refunds = append(d.Refunds, model.Refund{ID: rf.ID, Amount: rf.Amount, Status: string(rf.Status), Created: unixTime(rf.Created)})
	}
	return d
}

func (g *StripeGateway) PaymentDetail(ctx context.Context, paymentIntentID string) (model.PaymentDetail, error) {
	pi, err := g.c.V1PaymentIntents.Retrieve(ctx, paymentIntentID, &stripe.PaymentIntentRetrieveParams{
		Expand: []*string{stripe.String("latest_charge")},
	})
	if err != nil {
		return model.PaymentDetail{}, external(err)
	}
	var refunds []*stripe.Refund
	params := &stripe.RefundListParams{ListParams: listLimit(20), PaymentIntent: stripe.String(paymentIntentID)}
	for rf, err := range g.c.V1Refunds.List(ctx, params).All(ctx) {
		if err != nil {
			return model.PaymentDetail{}, external(err)
		}
		refunds = append(refunds, rf)
	}
	return paymentFromStripe(pi, refunds), nil
}

func (g *StripeGateway) Refund(ctx context.Context, paymentIntentID string, amount int64) error {
	if _, err := g.c.V1Refunds.Create(ctx, &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(paymentIntentID),
		Amount:        stripe.Int64(amount),
	}); err != nil {
		return external(err)
	}
	return nil
}
