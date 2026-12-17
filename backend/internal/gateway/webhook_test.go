package gateway

import (
	"errors"
	"testing"

	"github.com/stripe/stripe-go/v87/webhook"

	"stripe-api/internal/model"
)

const testSecret = "whsec_test"

func signed(payload string) ([]byte, string) {
	p := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: []byte(payload), Secret: testSecret})
	return p.Payload, p.Header
}

func TestParseWebhookCheckoutCompleted(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_1","object":"event","type":"checkout.session.completed","data":{"object":{"id":"cs_1","object":"checkout.session","payment_status":"paid","payment_intent":"pi_1","subscription":null,"amount_total":135000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != model.EventSessionCompleted || ev.SessionID != "cs_1" || ev.Unpaid || ev.AmountTotal != 135000 ||
		ev.PaymentIntentID == nil || *ev.PaymentIntentID != "pi_1" || ev.SubscriptionID != nil {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookUnpaidSubscription(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_2","object":"event","type":"checkout.session.completed","data":{"object":{"id":"cs_2","object":"checkout.session","payment_status":"unpaid","subscription":"sub_1","amount_total":99000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Unpaid || ev.SubscriptionID == nil || *ev.SubscriptionID != "sub_1" || ev.PaymentIntentID != nil {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookChargeRefunded(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_3","object":"event","type":"charge.refunded","data":{"object":{"id":"ch_1","object":"charge","payment_intent":"pi_1","amount_refunded":35000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != model.EventChargeRefunded || ev.ChargePaymentIntentID != "pi_1" || ev.AmountRefunded != 35000 {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookBadSignature(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	_, err := g.ParseWebhook([]byte(`{"id":"evt_4","type":"charge.refunded"}`), "t=1,v1=bad")
	var ve *model.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want ValidationError, got %v", err)
	}
}
