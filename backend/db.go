package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Order struct {
	ID              string     `json:"id"`
	Amount          int64      `json:"amount"`
	Currency        string     `json:"currency"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	Mode            string     `json:"mode"`
	StripeSessionID *string    `json:"stripe_session_id"`
	CustomerID      *string    `json:"customer_id"`
	ProductID       *string    `json:"product_id"`
	PaymentIntentID *string    `json:"payment_intent_id"`
	SubscriptionID  *string    `json:"subscription_id"`
	AmountPaid      *int64     `json:"amount_paid"`
	RefundedAmount  int64      `json:"refunded_amount"`
	CreatedAt       time.Time  `json:"created_at"`
	PaidAt          *time.Time `json:"paid_at"`
}

const schema = `
CREATE TABLE IF NOT EXISTS orders (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  amount            bigint NOT NULL CHECK (amount > 0),
  currency          text NOT NULL DEFAULT 'vnd',
  description       text NOT NULL DEFAULT '',
  status            text NOT NULL DEFAULT 'pending',
  stripe_session_id text UNIQUE,
  created_at        timestamptz NOT NULL DEFAULT now(),
  paid_at           timestamptz
);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_id       text;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS product_id        text;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS mode              text NOT NULL DEFAULT 'payment';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_intent_id text;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS subscription_id   text;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS amount_paid       bigint;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS refunded_amount   bigint NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS orders_customer_id_idx ON orders (customer_id);
CREATE INDEX IF NOT EXISTS orders_payment_intent_id_idx ON orders (payment_intent_id);
-- Backend nói chuyện trực tiếp với Postgres; bật RLS để Supabase public API không đọc được bảng này.
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;`

const orderCols = `id, amount, currency, description, status, mode, stripe_session_id, customer_id, product_id,
  payment_intent_id, subscription_id, amount_paid, refunded_amount, created_at, paid_at`

// Tổng tiền đã hoàn chỉ tăng (GREATEST), nên refund endpoint và webhook charge.refunded có thể chạy theo bất kỳ thứ tự nào.
const refundSQL = `UPDATE orders SET
  refunded_amount = GREATEST(refunded_amount, $1),
  status = CASE WHEN GREATEST(refunded_amount, $1) >= COALESCE(amount_paid, amount) THEN 'refunded' ELSE status END
WHERE payment_intent_id = $2`

func openDB(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	// Supabase pooler không hỗ trợ prepared statements ở chế độ transaction; dùng simple protocol cho chắc.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func scanOrder(row pgx.Row) (Order, error) {
	var o Order
	err := row.Scan(&o.ID, &o.Amount, &o.Currency, &o.Description, &o.Status, &o.Mode, &o.StripeSessionID,
		&o.CustomerID, &o.ProductID, &o.PaymentIntentID, &o.SubscriptionID, &o.AmountPaid, &o.RefundedAmount,
		&o.CreatedAt, &o.PaidAt)
	return o, err
}
