package model

import "time"

type Customer struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PriceID     string  `json:"price_id"`
	Amount      int64   `json:"amount"`
	Currency    string  `json:"currency"`
	Interval    *string `json:"interval"`
}

type Coupon struct {
	ID               string   `json:"id"`
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Currency         *string  `json:"currency"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}
