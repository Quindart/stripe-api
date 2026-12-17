package model

import "time"

type Refund struct {
	ID      string    `json:"id"`
	Amount  int64     `json:"amount"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}

type PaymentDetail struct {
	Status         string   `json:"status"`
	CardBrand      *string  `json:"card_brand"`
	CardLast4      *string  `json:"card_last4"`
	ReceiptURL     *string  `json:"receipt_url"`
	FailureMessage *string  `json:"failure_message"`
	AmountRefunded int64    `json:"amount_refunded"`
	Refunds        []Refund `json:"refunds"`
}
