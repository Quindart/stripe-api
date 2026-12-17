package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func moneyList(in []*stripe.BalanceAmount) []model.Money {
	out := []model.Money{}
	for _, m := range in {
		out = append(out, model.Money{Amount: m.Amount, Currency: string(m.Currency)})
	}
	return out
}

// Balance: số dư theo tiền tệ quyết toán của tài khoản (có thể là USD dù khách trả VND).
func (g *StripeGateway) Balance(ctx context.Context) (model.Balance, error) {
	b, err := g.c.V1Balance.Retrieve(ctx, &stripe.BalanceRetrieveParams{})
	if err != nil {
		return model.Balance{}, external(err)
	}
	out := model.Balance{Available: moneyList(b.Available), Pending: moneyList(b.Pending), Transactions: []model.BalanceTx{}}
	for t, err := range g.c.V1BalanceTransactions.List(ctx, &stripe.BalanceTransactionListParams{ListParams: listLimit(20)}).All(ctx) {
		if err != nil {
			return model.Balance{}, external(err)
		}
		out.Transactions = append(out.Transactions, model.BalanceTx{
			ID: t.ID, Type: string(t.Type), Amount: t.Amount, Fee: t.Fee, Net: t.Net,
			Currency: string(t.Currency), Created: unixTime(t.Created), Description: t.Description,
		})
	}
	return out, nil
}
