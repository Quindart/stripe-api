package gateway

import (
	"errors"
	"time"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

type StripeGateway struct {
	c             *stripe.Client
	webhookSecret string
}

func NewStripe(secretKey, webhookSecret string) *StripeGateway {
	return &StripeGateway{c: stripe.NewClient(secretKey), webhookSecret: webhookSecret}
}

func external(err error) error {
	msg := err.Error()
	var se *stripe.Error
	if errors.As(err, &se) && se.Msg != "" {
		msg = se.Msg
	}
	return &model.ExternalError{Msg: msg, Err: err}
}

func ptr[T any](v T) *T { return &v }

func unixTime(sec int64) time.Time { return time.Unix(sec, 0).UTC() }

func listLimit(n int64) stripe.ListParams {
	return stripe.ListParams{Limit: stripe.Int64(n), Single: true}
}
