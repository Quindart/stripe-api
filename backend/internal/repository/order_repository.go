package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stripe-api/internal/model"
)

const orderCols = `id, amount, currency, description, status, mode, stripe_session_id, customer_id, product_id,
  payment_intent_id, subscription_id, amount_paid, refunded_amount, created_at, paid_at`

// Tổng tiền đã hoàn chỉ tăng (GREATEST), nên refund endpoint và webhook charge.refunded có thể chạy theo bất kỳ thứ tự nào.
const refundSQL = `UPDATE orders SET
  refunded_amount = GREATEST(refunded_amount, $1),
  status = CASE WHEN GREATEST(refunded_amount, $1) >= COALESCE(amount_paid, amount) THEN 'refunded' ELSE status END
WHERE payment_intent_id = $2`

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository { return &OrderRepository{db: db} }

func scanOrder(row pgx.Row) (model.Order, error) {
	var o model.Order
	err := row.Scan(&o.ID, &o.Amount, &o.Currency, &o.Description, &o.Status, &o.Mode, &o.StripeSessionID,
		&o.CustomerID, &o.ProductID, &o.PaymentIntentID, &o.SubscriptionID, &o.AmountPaid, &o.RefundedAmount,
		&o.CreatedAt, &o.PaidAt)
	return o, err
}

func (r *OrderRepository) Create(ctx context.Context, o model.NewOrder) (string, error) {
	var id string
	err := r.db.QueryRow(ctx,
		`INSERT INTO orders (amount, currency, description, customer_id, product_id, mode)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		o.Amount, o.Currency, o.Description, o.CustomerID, o.ProductID, o.Mode).Scan(&id)
	return id, err
}

func (r *OrderRepository) SetSession(ctx context.Context, id, sessionID string) error {
	_, err := r.db.Exec(ctx, `UPDATE orders SET stripe_session_id = $1 WHERE id = $2`, sessionID, id)
	return err
}

func (r *OrderRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, id)
	return err
}

func (r *OrderRepository) Get(ctx context.Context, id string) (model.Order, error) {
	o, err := scanOrder(r.db.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id::text = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return o, model.NotFound("không tìm thấy đơn hàng")
	}
	return o, err
}

func (r *OrderRepository) List(ctx context.Context, customerID string) ([]model.Order, error) {
	q := `SELECT ` + orderCols + ` FROM orders`
	var args []any
	if customerID != "" {
		q += ` WHERE customer_id = $1`
		args = append(args, customerID)
	}
	rows, err := r.db.Query(ctx, q+` ORDER BY created_at DESC LIMIT 50`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []model.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *OrderRepository) MarkPaid(ctx context.Context, sessionID string, paymentIntentID, subscriptionID *string, amountPaid int64) error {
	_, err := r.db.Exec(ctx, `UPDATE orders SET status = 'paid', paid_at = now(),
		payment_intent_id = $2, subscription_id = $3, amount_paid = $4
		WHERE stripe_session_id = $1 AND status IN ('pending', 'expired')`,
		sessionID, paymentIntentID, subscriptionID, amountPaid)
	return err
}

func (r *OrderRepository) MarkExpired(ctx context.Context, sessionID string) error {
	_, err := r.db.Exec(ctx, `UPDATE orders SET status = 'expired' WHERE stripe_session_id = $1 AND status = 'pending'`, sessionID)
	return err
}

func (r *OrderRepository) ApplyRefund(ctx context.Context, paymentIntentID string, refundedTotal int64) error {
	_, err := r.db.Exec(ctx, refundSQL, refundedTotal, paymentIntentID)
	return err
}
