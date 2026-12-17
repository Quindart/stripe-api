package service

import (
	"context"

	"stripe-api/internal/model"
)

type paidCall struct {
	sessionID  string
	pi, sub    *string
	amountPaid int64
}

type fakeStore struct {
	nextID    string
	created   []model.NewOrder
	sessions  map[string]string
	deleted   []string
	orders    map[string]model.Order
	paid      []paidCall
	expired   []string
	refunds   map[string]int64
	createErr error
}

func newFakeStore() *fakeStore {
	return &fakeStore{nextID: "order-1", sessions: map[string]string{}, orders: map[string]model.Order{}, refunds: map[string]int64{}}
}

func (f *fakeStore) Create(_ context.Context, o model.NewOrder) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	f.created = append(f.created, o)
	return f.nextID, nil
}

func (f *fakeStore) SetSession(_ context.Context, id, sessionID string) error {
	f.sessions[id] = sessionID
	return nil
}

func (f *fakeStore) Delete(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fakeStore) Get(_ context.Context, id string) (model.Order, error) {
	o, ok := f.orders[id]
	if !ok {
		return o, model.NotFound("không tìm thấy đơn hàng")
	}
	return o, nil
}

func (f *fakeStore) List(context.Context, string) ([]model.Order, error) { return nil, nil }

func (f *fakeStore) MarkPaid(_ context.Context, sessionID string, pi, sub *string, amountPaid int64) error {
	f.paid = append(f.paid, paidCall{sessionID, pi, sub, amountPaid})
	return nil
}

func (f *fakeStore) MarkExpired(_ context.Context, sessionID string) error {
	f.expired = append(f.expired, sessionID)
	return nil
}

func (f *fakeStore) ApplyRefund(_ context.Context, pi string, total int64) error {
	f.refunds[pi] = total
	for id, o := range f.orders {
		if o.PaymentIntentID != nil && *o.PaymentIntentID == pi {
			o.RefundedAmount = total
			if total >= o.Paid() {
				o.Status = model.StatusRefunded
			}
			f.orders[id] = o
		}
	}
	return nil
}

type refundCall struct {
	pi     string
	amount int64
}

type fakeGateway struct {
	PaymentGateway
	product    model.Product
	sellable   bool
	productErr error
	sessionErr error
	sessions   []model.SessionParams
	refunds    []refundCall
	event      model.WebhookEvent
	parseErr   error
}

func (f *fakeGateway) GetProduct(context.Context, string) (model.Product, bool, error) {
	return f.product, f.sellable, f.productErr
}

func (f *fakeGateway) CreateCheckoutSession(_ context.Context, p model.SessionParams) (model.Session, error) {
	f.sessions = append(f.sessions, p)
	if f.sessionErr != nil {
		return model.Session{}, f.sessionErr
	}
	return model.Session{ID: "cs_1", URL: "https://checkout.stripe.com/c/pay/cs_1"}, nil
}

func (f *fakeGateway) Refund(_ context.Context, pi string, amount int64) error {
	f.refunds = append(f.refunds, refundCall{pi, amount})
	return nil
}

func (f *fakeGateway) ParseWebhook([]byte, string) (model.WebhookEvent, error) {
	return f.event, f.parseErr
}

func str(s string) *string { return &s }
func i64(v int64) *int64   { return &v }
