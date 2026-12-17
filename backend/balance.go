package main

import (
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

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

type BalanceOut struct {
	Available    []Money     `json:"available"`
	Pending      []Money     `json:"pending"`
	Transactions []BalanceTx `json:"transactions"`
}

func moneyList(in []*stripe.BalanceAmount) []Money {
	out := []Money{}
	for _, m := range in {
		out = append(out, Money{Amount: m.Amount, Currency: string(m.Currency)})
	}
	return out
}

// GET /api/balance: số dư theo tiền tệ quyết toán của tài khoản (có thể là USD dù khách trả VND).
func (a *App) getBalance(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	b, err := a.stripe.V1Balance.Retrieve(ctx, &stripe.BalanceRetrieveParams{})
	if err != nil {
		writeStripeError(w, "balance", err)
		return
	}
	out := BalanceOut{Available: moneyList(b.Available), Pending: moneyList(b.Pending), Transactions: []BalanceTx{}}
	for t, err := range a.stripe.V1BalanceTransactions.List(ctx, &stripe.BalanceTransactionListParams{ListParams: listLimit(20)}).All(ctx) {
		if err != nil {
			writeStripeError(w, "balance transactions", err)
			return
		}
		out.Transactions = append(out.Transactions, BalanceTx{
			ID: t.ID, Type: string(t.Type), Amount: t.Amount, Fee: t.Fee, Net: t.Net,
			Currency: string(t.Currency), Created: unixTime(t.Created), Description: t.Description,
		})
	}
	writeJSON(w, http.StatusOK, out)
}
