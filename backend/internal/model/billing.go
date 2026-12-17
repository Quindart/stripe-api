package model

import "time"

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

type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type BalanceTx struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Amount      int64     `json:"amount"`
	Fee         int64     `json:"fee"`
	Net         int64     `json:"net"`
	Currency    string    `json:"currency"`
	Created     time.Time `json:"created"`
	Description string    `json:"description"`
}

type Balance struct {
	Available    []Money     `json:"available"`
	Pending      []Money     `json:"pending"`
	Transactions []BalanceTx `json:"transactions"`
}
