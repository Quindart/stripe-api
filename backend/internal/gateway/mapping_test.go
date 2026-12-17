package gateway

import (
	"testing"

	"github.com/stripe/stripe-go/v87"
)

func TestProductDTO(t *testing.T) {
	oneTime := &stripe.Product{ID: "prod_1", Name: "Áo", Description: "Cotton", DefaultPrice: &stripe.Price{
		ID: "price_1", UnitAmount: 150000, Currency: "vnd"}}
	got, ok := productFromStripe(oneTime)
	if !ok || got.ID != "prod_1" || got.PriceID != "price_1" || got.Amount != 150000 || got.Currency != "vnd" || got.Interval != nil {
		t.Fatalf("one-time: got %+v ok=%v", got, ok)
	}

	monthly := &stripe.Product{ID: "prod_2", Name: "Gói", DefaultPrice: &stripe.Price{
		ID: "price_2", UnitAmount: 99000, Currency: "vnd", Recurring: &stripe.PriceRecurring{Interval: "month"}}}
	got, ok = productFromStripe(monthly)
	if !ok || got.Interval == nil || *got.Interval != "month" {
		t.Fatalf("monthly: got %+v ok=%v", got, ok)
	}

	if _, ok := productFromStripe(&stripe.Product{ID: "prod_3"}); ok {
		t.Fatal("product without default price should be skipped")
	}
	if _, ok := productFromStripe(&stripe.Product{ID: "prod_4", DefaultPrice: &stripe.Price{ID: "price_4"}}); ok {
		t.Fatal("unexpanded default price should be skipped")
	}
}
func TestPaymentDTO(t *testing.T) {
	pi := &stripe.PaymentIntent{Status: "succeeded", LatestCharge: &stripe.Charge{
		AmountRefunded: 10000,
		ReceiptURL:     "https://pay.stripe.com/receipts/x",
		PaymentMethodDetails: &stripe.ChargePaymentMethodDetails{
			Card: &stripe.ChargePaymentMethodDetailsCard{Brand: "visa", Last4: "4242"},
		},
	}}
	refunds := []*stripe.Refund{{ID: "re_1", Amount: 10000, Status: "succeeded", Created: 1_700_000_000}}
	d := paymentFromStripe(pi, refunds)
	if d.Status != "succeeded" || d.CardBrand == nil || *d.CardBrand != "visa" || *d.CardLast4 != "4242" ||
		d.ReceiptURL == nil || d.AmountRefunded != 10000 || d.FailureMessage != nil {
		t.Fatalf("got %+v", d)
	}
	if len(d.Refunds) != 1 || d.Refunds[0].ID != "re_1" || d.Refunds[0].Created.Unix() != 1_700_000_000 {
		t.Fatalf("refunds: %+v", d.Refunds)
	}

	failed := paymentFromStripe(&stripe.PaymentIntent{Status: "requires_payment_method",
		LastPaymentError: &stripe.Error{Msg: "Your card was declined."}}, nil)
	if failed.FailureMessage == nil || *failed.FailureMessage != "Your card was declined." || failed.CardBrand != nil {
		t.Fatalf("failed: %+v", failed)
	}
	if failed.Refunds == nil {
		t.Fatal("refunds must be [] not null")
	}
}
func TestSubscriptionDTO(t *testing.T) {
	s := &stripe.Subscription{ID: "sub_1", Status: "active", CancelAtPeriodEnd: true, Items: &stripe.SubscriptionItemList{
		Data: []*stripe.SubscriptionItem{{CurrentPeriodEnd: 1_800_000_000, Price: &stripe.Price{
			UnitAmount: 99000, Currency: "vnd", Recurring: &stripe.PriceRecurring{Interval: "month"},
			Product: &stripe.Product{ID: "prod_2"}}}},
	}}
	d := subscriptionFromStripe(s, map[string]string{"prod_2": "Gói Pro"})
	if d.ID != "sub_1" || d.Status != "active" || !d.CancelAtPeriodEnd || d.ProductName != "Gói Pro" ||
		d.Amount != 99000 || d.Currency != "vnd" || d.Interval != "month" ||
		d.CurrentPeriodEnd == nil || d.CurrentPeriodEnd.Unix() != 1_800_000_000 {
		t.Fatalf("got %+v", d)
	}
	empty := subscriptionFromStripe(&stripe.Subscription{ID: "sub_2", Status: "canceled"}, nil)
	if empty.CurrentPeriodEnd != nil || empty.ProductName != "" {
		t.Fatalf("empty: %+v", empty)
	}
}

func TestCouponDTO(t *testing.T) {
	pct := couponFromStripe(&stripe.PromotionCode{ID: "promo_1", Code: "GIAM10", Promotion: &stripe.PromotionCodePromotion{
		Coupon: &stripe.Coupon{PercentOff: 10, Duration: "repeating", DurationInMonths: 3}}})
	if pct.Code != "GIAM10" || pct.PercentOff == nil || *pct.PercentOff != 10 || pct.AmountOff != nil ||
		pct.Duration != "repeating" || pct.DurationInMonths == nil || *pct.DurationInMonths != 3 {
		t.Fatalf("percent: %+v", pct)
	}
	amt := couponFromStripe(&stripe.PromotionCode{ID: "promo_2", Code: "BOT20K", Promotion: &stripe.PromotionCodePromotion{
		Coupon: &stripe.Coupon{AmountOff: 20000, Currency: "vnd", Duration: "once"}}})
	if amt.AmountOff == nil || *amt.AmountOff != 20000 || amt.Currency == nil || *amt.Currency != "vnd" ||
		amt.PercentOff != nil || amt.DurationInMonths != nil {
		t.Fatalf("amount: %+v", amt)
	}
}
