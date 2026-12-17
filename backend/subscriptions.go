package main

import (
	"context"
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

type Subscription struct {
	ID                string     `json:"id"`
	Status            string     `json:"status"`
	ProductName       string     `json:"product_name"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	Interval          string     `json:"interval"`
	CurrentPeriodEnd  *time.Time `json:"current_period_end"`
	CancelAtPeriodEnd bool       `json:"cancel_at_period_end"`
}

// Ở API version mới, current_period_end nằm ở subscription item.
func subscriptionDTO(s *stripe.Subscription, names map[string]string) Subscription {
	d := Subscription{ID: s.ID, Status: string(s.Status), CancelAtPeriodEnd: s.CancelAtPeriodEnd}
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

func (a *App) subscriptionsOut(ctx context.Context, subs []*stripe.Subscription) ([]Subscription, error) {
	names, err := a.productNames(ctx, subProductIDs(subs))
	if err != nil {
		return nil, err
	}
	out := []Subscription{}
	for _, s := range subs {
		out = append(out, subscriptionDTO(s, names))
	}
	return out, nil
}

// GET /api/subscriptions?customer_id=
func (a *App) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	customer := r.URL.Query().Get("customer_id")
	if !isID(customer, "cus_") {
		writeError(w, http.StatusBadRequest, "chưa chọn khách hàng")
		return
	}
	ctx := r.Context()
	params := &stripe.SubscriptionListParams{ListParams: listLimit(20), Customer: stripe.String(customer), Status: stripe.String("all")}
	var subs []*stripe.Subscription
	for s, err := range a.stripe.V1Subscriptions.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list subscriptions", err)
			return
		}
		subs = append(subs, s)
	}
	out, err := a.subscriptionsOut(ctx, subs)
	if err != nil {
		writeStripeError(w, "product names", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/subscriptions/{id}/cancel: huỷ ở cuối kỳ.
func (a *App) cancelSubscription(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isID(id, "sub_") {
		writeError(w, http.StatusBadRequest, "subscription id không hợp lệ")
		return
	}
	ctx := r.Context()
	s, err := a.stripe.V1Subscriptions.Update(ctx, id, &stripe.SubscriptionUpdateParams{CancelAtPeriodEnd: stripe.Bool(true)})
	if err != nil {
		writeStripeError(w, "cancel subscription", err)
		return
	}
	out, err := a.subscriptionsOut(ctx, []*stripe.Subscription{s})
	if err != nil {
		writeStripeError(w, "product names", err)
		return
	}
	writeJSON(w, http.StatusOK, out[0])
}

// POST /api/billing-portal
func (a *App) createBillingPortal(w http.ResponseWriter, r *http.Request) {
	var req portalRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !isID(req.CustomerID, "cus_") {
		writeError(w, http.StatusBadRequest, "chưa chọn khách hàng")
		return
	}
	sess, err := a.stripe.V1BillingPortalSessions.Create(r.Context(), &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(req.CustomerID),
		ReturnURL: stripe.String(a.frontendURL + "/#subscriptions"),
	})
	if err != nil {
		writeStripeError(w, "billing portal", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": sess.URL})
}
