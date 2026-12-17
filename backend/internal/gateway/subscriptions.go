package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

// Ở API version mới, current_period_end nằm ở subscription item.
func subscriptionFromStripe(s *stripe.Subscription, names map[string]string) model.Subscription {
	d := model.Subscription{ID: s.ID, Status: string(s.Status), CancelAtPeriodEnd: s.CancelAtPeriodEnd}
	if s.Items == nil || len(s.Items.Data) == 0 {
		return d
	}
	it := s.Items.Data[0]
	if it.CurrentPeriodEnd > 0 {
		d.CurrentPeriodEnd = ptr(unixTime(it.CurrentPeriodEnd))
	}
	if pr := it.Price; pr != nil {
		d.Amount, d.Currency = pr.UnitAmount, string(pr.Currency)
		if pr.Recurring != nil {
			d.Interval = string(pr.Recurring.Interval)
		}
		if pr.Product != nil {
			d.ProductName = names[pr.Product.ID]
		}
	}
	return d
}

func subProductIDs(subs []*stripe.Subscription) []string {
	var ids []string
	for _, s := range subs {
		if s.Items != nil && len(s.Items.Data) > 0 && s.Items.Data[0].Price != nil && s.Items.Data[0].Price.Product != nil {
			ids = append(ids, s.Items.Data[0].Price.Product.ID)
		}
	}
	return ids
}

func (g *StripeGateway) subscriptionsOut(ctx context.Context, subs []*stripe.Subscription) ([]model.Subscription, error) {
	names, err := g.productNames(ctx, subProductIDs(subs))
	if err != nil {
		return nil, err
	}
	out := []model.Subscription{}
	for _, s := range subs {
		out = append(out, subscriptionFromStripe(s, names))
	}
	return out, nil
}

func (g *StripeGateway) ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error) {
	params := &stripe.SubscriptionListParams{ListParams: listLimit(20), Customer: stripe.String(customerID), Status: stripe.String("all")}
	var subs []*stripe.Subscription
	for s, err := range g.c.V1Subscriptions.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		subs = append(subs, s)
	}
	return g.subscriptionsOut(ctx, subs)
}

func (g *StripeGateway) CancelSubscription(ctx context.Context, id string) (model.Subscription, error) {
	s, err := g.c.V1Subscriptions.Update(ctx, id, &stripe.SubscriptionUpdateParams{CancelAtPeriodEnd: stripe.Bool(true)})
	if err != nil {
		return model.Subscription{}, external(err)
	}
	out, err := g.subscriptionsOut(ctx, []*stripe.Subscription{s})
	if err != nil {
		return model.Subscription{}, err
	}
	return out[0], nil
}

func (g *StripeGateway) BillingPortalURL(ctx context.Context, customerID, returnURL string) (string, error) {
	sess, err := g.c.V1BillingPortalSessions.Create(ctx, &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(customerID),
		ReturnURL: stripe.String(returnURL),
	})
	if err != nil {
		return "", external(err)
	}
	return sess.URL, nil
}
