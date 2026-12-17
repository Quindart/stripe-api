package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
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
