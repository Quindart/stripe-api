# Backend `internal/` layout: kế hoạch triển khai

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Tách backend Go từ một package `main` phẳng thành `cmd/server` + `internal/{config, model, repository, gateway, service, handler}` mà không đổi hành vi bên ngoài.

**Architecture:** `handler → service → model`. Service phụ thuộc hai interface (`OrderStore`, `PaymentGateway`), do `repository` (pgx) và `gateway` (stripe-go) hiện thực. Lỗi là các kiểu trong `model` và được handler chuyển sang mã HTTP ở một chỗ duy nhất.

**Tech Stack:** Go 1.26, stripe-go v87.2.0, pgx v5, godotenv.

**Spec:** `docs/superpowers/specs/2026-12-17-backend-internal-layout-design.md`

## Global Constraints

- Đường dẫn, JSON, mã HTTP, thông báo lỗi, schema DB, biến môi trường giữ nguyên. Riêng webhook vẫn chỉ trả status code, không có body.
- Không viết comment mới (`AGENTS.md`). Comment có sẵn đi theo code khi code được chuyển đi.
- Không thêm hay nâng dependency. Module path vẫn là `stripe-api`.
- Không hardcode: tiền tệ dùng `model.CurrencyVND`, mode dùng `model.ModePayment` / `model.ModeSubscription`.
- Git: nhánh `refactor/backend-internal-layout` tách từ `develop`. Mỗi task một commit Conventional Commits, scope `api`, kèm dòng `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Không push lên `main`.
- Code ở thư mục gốc `backend/*.go` vẫn biên dịch được cho tới Task 5. Từ Task 1 đến Task 4, code mới và code cũ cùng tồn tại ở hai package khác nhau.

---

### Task 1: Nhánh git và package `model`

**Files:**
- Create: `backend/internal/model/{errors,order,catalog,billing,payment,webhook,request}.go`
- Create: `backend/internal/model/request_test.go` (lấy từ `backend/validate_test.go` qua `sed`)

**Interfaces:**
- Produces: `ErrNotFound`, `ValidationError`, `NotFoundError`, `ExternalError`, `InternalError` + `Invalid`, `Invalidf`, `NotFound`, `Internal`; hằng `CurrencyVND`, `ModePayment`, `ModeSubscription`, `Status*`, `Event*`; kiểu `Order, NewOrder, CheckoutResponse, Session, SessionParams, Customer, Product, Subscription, Coupon, Money, BalanceTx, Balance, Refund, PaymentDetail, WebhookEvent`; request `CheckoutRequest, CustomerCreate, ProductCreate, RefundRequest, CouponCreate, PortalRequest` với `Validate() error`; `MaxAmount, ValidAmount, IsID, ResolveRefund`.

- [ ] **Step 1: Tạo nhánh**

```bash
cd /Users/quindart/dev/stripe-api
git switch -c develop main && git push -u origin develop
git switch -c refactor/backend-internal-layout develop
```

- [ ] **Step 2: Chuyển test trước (TDD), chạy để thấy lỗi**

```bash
cd backend && mkdir -p internal/model
sed -e 's/^package main/package model/' \
    -e 's/checkoutRequest/CheckoutRequest/g; s/customerRequest/CustomerCreate/g; s/productRequest/ProductCreate/g; s/couponRequest/CouponCreate/g' \
    -e 's/resolveRefund(/ResolveRefund(/g; s/maxAmount/MaxAmount/g; s/\.validate()/.Validate()/g' \
    validate_test.go > internal/model/request_test.go
go test ./internal/model/
```
Expected: FAIL `undefined: CheckoutRequest`.

- [ ] **Step 3: `internal/model/errors.go`**

```go
package model

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func Invalid(msg string) error { return &ValidationError{Msg: msg} }

func Invalidf(format string, a ...any) error { return &ValidationError{Msg: fmt.Sprintf(format, a...)} }

type NotFoundError struct{ Msg string }

func (e *NotFoundError) Error() string { return e.Msg }

func (e *NotFoundError) Is(target error) bool { return target == ErrNotFound }

func NotFound(msg string) error { return &NotFoundError{Msg: msg} }

type ExternalError struct {
	Msg string
	Err error
}

func (e *ExternalError) Error() string { return "Stripe: " + e.Msg }

func (e *ExternalError) Unwrap() error { return e.Err }

type InternalError struct {
	Msg string
	Err error
}

func (e *InternalError) Error() string { return e.Msg + ": " + e.Err.Error() }

func (e *InternalError) Unwrap() error { return e.Err }

func Internal(msg string, err error) error { return &InternalError{Msg: msg, Err: err} }
```

- [ ] **Step 4: `internal/model/order.go`**

```go
package model

import "time"

const (
	CurrencyVND = "vnd"

	ModePayment      = "payment"
	ModeSubscription = "subscription"

	StatusPending  = "pending"
	StatusPaid     = "paid"
	StatusExpired  = "expired"
	StatusRefunded = "refunded"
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

func (o Order) Paid() int64 {
	if o.AmountPaid != nil {
		return *o.AmountPaid
	}
	return o.Amount
}

type NewOrder struct {
	Amount      int64
	Currency    string
	Description string
	CustomerID  string
	ProductID   *string
	Mode        string
}

type CheckoutResponse struct {
	OrderID string `json:"order_id"`
	URL     string `json:"url"`
}

type Session struct {
	ID  string
	URL string
}

type SessionParams struct {
	Mode       string
	CustomerID string
	OrderID    string
	PriceID    string
	Amount     int64
	Name       string
	SuccessURL string
	CancelURL  string
}
```

- [ ] **Step 5: `internal/model/catalog.go`**

```go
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
```

- [ ] **Step 6: `internal/model/billing.go`**

```go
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
```

- [ ] **Step 7: `internal/model/payment.go`**

```go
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
```

- [ ] **Step 8: `internal/model/webhook.go`**

```go
package model

const (
	EventSessionCompleted      = "checkout.session.completed"
	EventSessionAsyncSucceeded = "checkout.session.async_payment_succeeded"
	EventSessionExpired        = "checkout.session.expired"
	EventSessionAsyncFailed    = "checkout.session.async_payment_failed"
	EventChargeRefunded        = "charge.refunded"
)

type WebhookEvent struct {
	Type                  string
	SessionID             string
	Unpaid                bool
	PaymentIntentID       *string
	SubscriptionID        *string
	AmountTotal           int64
	ChargePaymentIntentID string
	AmountRefunded        int64
}
```

- [ ] **Step 9: `internal/model/request.go`** (nội dung `validate.go`, đổi tên export, lỗi dùng `Invalid`)

```go
package model

import (
	"net/mail"
	"regexp"
	"strings"
)

const MaxAmount = 99_999_999 // giới hạn 8 chữ số của Stripe

func ValidAmount(n int64) bool { return n >= 1 && n <= MaxAmount }

func IsID(s, prefix string) bool { return strings.HasPrefix(s, prefix) && len(s) > len(prefix) }

func tooLong(s string, max int) bool { return len([]rune(s)) > max }

var errAmount = Invalid("số tiền phải từ 1 đến 99.999.999 VND")

type CheckoutRequest struct {
	CustomerID  string `json:"customer_id"`
	ProductID   string `json:"product_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

func (r *CheckoutRequest) Validate() error {
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.ProductID = strings.TrimSpace(r.ProductID)
	r.Description = strings.TrimSpace(r.Description)
	if !IsID(r.CustomerID, "cus_") {
		return Invalid("chưa chọn khách hàng")
	}
	if r.ProductID != "" {
		if r.Amount != 0 {
			return Invalid("chỉ gửi product_id hoặc amount, không gửi cả hai")
		}
		if !IsID(r.ProductID, "prod_") {
			return Invalid("product_id không hợp lệ")
		}
		return nil
	}
	if !ValidAmount(r.Amount) {
		return errAmount
	}
	if tooLong(r.Description, 200) {
		return Invalid("mô tả tối đa 200 ký tự")
	}
	return nil
}

type CustomerCreate struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r *CustomerCreate) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
	if tooLong(r.Name, 100) {
		return Invalid("tên tối đa 100 ký tự")
	}
	addr, err := mail.ParseAddress(r.Email)
	if err != nil || addr.Address != r.Email {
		return Invalid("email không hợp lệ")
	}
	return nil
}

type ProductCreate struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Amount      int64   `json:"amount"`
	Interval    *string `json:"interval"`
}

func (r *ProductCreate) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	if r.Interval != nil && *r.Interval == "" {
		r.Interval = nil
	}
	if r.Name == "" || tooLong(r.Name, 100) {
		return Invalid("tên sản phẩm phải có, tối đa 100 ký tự")
	}
	if tooLong(r.Description, 500) {
		return Invalid("mô tả tối đa 500 ký tự")
	}
	if !ValidAmount(r.Amount) {
		return errAmount
	}
	if r.Interval != nil && *r.Interval != "month" && *r.Interval != "year" {
		return Invalid("chu kỳ chỉ được là month hoặc year")
	}
	return nil
}

type RefundRequest struct {
	Amount *int64 `json:"amount"`
}

// ResolveRefund trả số tiền sẽ hoàn: bỏ trống thì hoàn phần còn lại.
func ResolveRefund(requested *int64, paid, refunded int64) (int64, error) {
	remaining := paid - refunded
	if remaining <= 0 {
		return 0, Invalid("đơn đã được hoàn hết")
	}
	if requested == nil {
		return remaining, nil
	}
	if *requested < 1 || *requested > remaining {
		return 0, Invalidf("số tiền hoàn phải từ 1 đến %d", remaining)
	}
	return *requested, nil
}

var couponCode = regexp.MustCompile(`^[A-Z0-9_-]{3,30}$`)

type CouponCreate struct {
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func (r *CouponCreate) Validate() error {
	r.Code = strings.ToUpper(strings.TrimSpace(r.Code))
	if !couponCode.MatchString(r.Code) {
		return Invalid("mã gồm 3–30 ký tự: chữ, số, - hoặc _")
	}
	if (r.PercentOff == nil) == (r.AmountOff == nil) {
		return Invalid("chọn đúng một kiểu giảm: phần trăm hoặc số tiền")
	}
	if r.PercentOff != nil && (*r.PercentOff <= 0 || *r.PercentOff > 100) {
		return Invalid("phần trăm giảm phải lớn hơn 0 và tối đa 100")
	}
	if r.AmountOff != nil && !ValidAmount(*r.AmountOff) {
		return errAmount
	}
	switch r.Duration {
	case "repeating":
		if r.DurationInMonths == nil || *r.DurationInMonths < 1 || *r.DurationInMonths > 36 {
			return Invalid("số tháng áp dụng phải từ 1 đến 36")
		}
	case "once", "forever":
		if r.DurationInMonths != nil {
			return Invalid("chỉ ghi số tháng khi chọn áp dụng N tháng")
		}
	default:
		return Invalid("thời hạn chỉ được là once, forever hoặc repeating")
	}
	return nil
}

type PortalRequest struct {
	CustomerID string `json:"customer_id"`
}
```

- [ ] **Step 10: Chạy test, rồi commit**

```bash
cd backend && gofmt -l internal; go vet ./... && go test ./internal/model/
git add internal/model && git commit -m "refactor(api): add internal/model with domain types, requests and errors" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
Expected: PASS (đủ 5 nhóm test cũ).

---

### Task 2: `config` và `repository`

**Files:**
- Create: `backend/internal/config/config.go`, `backend/internal/repository/postgres.go`, `backend/internal/repository/order_repository.go`

**Interfaces:**
- Consumes: `model.Order`, `model.NewOrder`, `model.NotFound`
- Produces: `config.Load() (config.Config, error)` với các trường `Port, FrontendURL, StripeSecretKey, StripeWebhookSecret, DatabaseURL`; `repository.Open(ctx, url) (*pgxpool.Pool, error)`; `repository.NewOrderRepository(*pgxpool.Pool) *OrderRepository` với các method `Create, SetSession, Delete, Get, List, MarkPaid, MarkExpired, ApplyRefund` (chữ ký đúng như `service.OrderStore` ở Task 4)

- [ ] **Step 1: `internal/config/config.go`**

```go
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	FrontendURL         string
	StripeSecretKey     string
	StripeWebhookSecret string
	DatabaseURL         string
}

func Load() (Config, error) {
	_ = godotenv.Load() // đọc backend/.env nếu có
	c := Config{
		Port:                envOr("PORT", "8080"),
		FrontendURL:         envOr("FRONTEND_URL", "http://localhost:5173"),
		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
	}
	var missing []string
	for _, kv := range [][2]string{
		{"STRIPE_SECRET_KEY", c.StripeSecretKey},
		{"STRIPE_WEBHOOK_SECRET", c.StripeWebhookSecret},
		{"DATABASE_URL", c.DatabaseURL},
	} {
		if kv[1] == "" {
			missing = append(missing, kv[0])
		}
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing env %s (xem backend/.env.example)", strings.Join(missing, ", "))
	}
	return c, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
```

- [ ] **Step 2: `internal/repository/postgres.go`** (schema và `Open` chuyển nguyên từ `db.go`)

```go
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
```

- [ ] **Step 3: `internal/repository/order_repository.go`**

```go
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
```

- [ ] **Step 4: Build, commit**

```bash
cd backend && gofmt -l internal; go vet ./... && go build ./...
git add internal/config internal/repository && git commit -m "refactor(api): add internal/config and Postgres order repository" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
Repository được kiểm tra thật ở bước hồi quy (Task 6), vì nó cần Postgres.

---

### Task 3: `gateway` (Stripe)

**Files:**
- Create: `backend/internal/gateway/{stripe,customers,products,checkout,payments,subscriptions,coupons,balance,webhook}.go`
- Create: `backend/internal/gateway/mapping_test.go` (lấy từ `backend/dto_test.go` qua `sed`), `backend/internal/gateway/webhook_test.go`

**Interfaces:**
- Consumes: các kiểu trong `model`
- Produces: `gateway.NewStripe(secretKey, webhookSecret string) *StripeGateway` với các method: `ListCustomers(ctx) ([]model.Customer, error)`, `CreateCustomer(ctx, model.CustomerCreate) (model.Customer, error)`, `ListProducts(ctx) ([]model.Product, error)`, `GetProduct(ctx, id) (model.Product, bool, error)`, `CreateProduct(ctx, model.ProductCreate) (model.Product, error)`, `ArchiveProduct(ctx, id) error`, `CreateCheckoutSession(ctx, model.SessionParams) (model.Session, error)`, `PaymentDetail(ctx, paymentIntentID) (model.PaymentDetail, error)`, `Refund(ctx, paymentIntentID string, amount int64) error`, `ListSubscriptions(ctx, customerID) ([]model.Subscription, error)`, `CancelSubscription(ctx, id) (model.Subscription, error)`, `BillingPortalURL(ctx, customerID, returnURL string) (string, error)`, `ListCoupons(ctx) ([]model.Coupon, error)`, `CreateCoupon(ctx, model.CouponCreate) (model.Coupon, error)`, `Balance(ctx) (model.Balance, error)`, `ParseWebhook(payload []byte, signature string) (model.WebhookEvent, error)`. Mọi lỗi Stripe đều trả `*model.ExternalError`.

- [ ] **Step 1: Chuyển test mapping và viết test webhook (TDD), chạy để thấy lỗi**

```bash
cd backend && mkdir -p internal/gateway
sed -e 's/^package main/package gateway/' \
    -e 's/productDTO(/productFromStripe(/g; s/paymentDTO(/paymentFromStripe(/g; s/subscriptionDTO(/subscriptionFromStripe(/g; s/couponDTO(/couponFromStripe(/g' \
    dto_test.go > internal/gateway/mapping_test.go
```

`internal/gateway/webhook_test.go`:

```go
package gateway

import (
	"errors"
	"testing"

	"github.com/stripe/stripe-go/v87/webhook"

	"stripe-api/internal/model"
)

const testSecret = "whsec_test"

func signed(payload string) ([]byte, string) {
	p := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: []byte(payload), Secret: testSecret})
	return p.Payload, p.Header
}

func TestParseWebhookCheckoutCompleted(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_1","object":"event","type":"checkout.session.completed","data":{"object":{"id":"cs_1","object":"checkout.session","payment_status":"paid","payment_intent":"pi_1","subscription":null,"amount_total":135000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != model.EventSessionCompleted || ev.SessionID != "cs_1" || ev.Unpaid || ev.AmountTotal != 135000 ||
		ev.PaymentIntentID == nil || *ev.PaymentIntentID != "pi_1" || ev.SubscriptionID != nil {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookUnpaidSubscription(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_2","object":"event","type":"checkout.session.completed","data":{"object":{"id":"cs_2","object":"checkout.session","payment_status":"unpaid","subscription":"sub_1","amount_total":99000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Unpaid || ev.SubscriptionID == nil || *ev.SubscriptionID != "sub_1" || ev.PaymentIntentID != nil {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookChargeRefunded(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	body, sig := signed(`{"id":"evt_3","object":"event","type":"charge.refunded","data":{"object":{"id":"ch_1","object":"charge","payment_intent":"pi_1","amount_refunded":35000}}}`)
	ev, err := g.ParseWebhook(body, sig)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != model.EventChargeRefunded || ev.ChargePaymentIntentID != "pi_1" || ev.AmountRefunded != 35000 {
		t.Fatalf("got %+v", ev)
	}
}

func TestParseWebhookBadSignature(t *testing.T) {
	g := NewStripe("sk_test_x", testSecret)
	_, err := g.ParseWebhook([]byte(`{"id":"evt_4","type":"charge.refunded"}`), "t=1,v1=bad")
	var ve *model.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want ValidationError, got %v", err)
	}
}
```

Run: `go test ./internal/gateway/`
Expected: FAIL `undefined: productFromStripe`, `undefined: NewStripe`.

- [ ] **Step 2: `internal/gateway/stripe.go`**

```go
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
```

- [ ] **Step 3: `internal/gateway/customers.go`**

```go
package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func customerFromStripe(c *stripe.Customer) model.Customer {
	return model.Customer{ID: c.ID, Name: c.Name, Email: c.Email, Created: unixTime(c.Created)}
}

func (g *StripeGateway) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	out := []model.Customer{}
	for c, err := range g.c.V1Customers.List(ctx, &stripe.CustomerListParams{ListParams: listLimit(50)}).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		out = append(out, customerFromStripe(c))
	}
	return out, nil
}

func (g *StripeGateway) CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error) {
	params := &stripe.CustomerCreateParams{Email: stripe.String(req.Email)}
	if req.Name != "" {
		params.Name = stripe.String(req.Name)
	}
	c, err := g.c.V1Customers.Create(ctx, params)
	if err != nil {
		return model.Customer{}, external(err)
	}
	return customerFromStripe(c), nil
}
```

- [ ] **Step 4: `internal/gateway/products.go`**

```go
package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

// productFromStripe cần default_price đã expand (có currency). Không có giá thì không bán được, nên bỏ qua.
func productFromStripe(p *stripe.Product) (model.Product, bool) {
	pr := p.DefaultPrice
	if pr == nil || pr.ID == "" || pr.Currency == "" {
		return model.Product{}, false
	}
	d := model.Product{ID: p.ID, Name: p.Name, Description: p.Description, PriceID: pr.ID, Amount: pr.UnitAmount, Currency: string(pr.Currency)}
	if pr.Recurring != nil {
		d.Interval = ptr(string(pr.Recurring.Interval))
	}
	return d, true
}

func (g *StripeGateway) ListProducts(ctx context.Context) ([]model.Product, error) {
	params := &stripe.ProductListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.default_price")},
	}
	out := []model.Product{}
	for p, err := range g.c.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		if d, ok := productFromStripe(p); ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func (g *StripeGateway) GetProduct(ctx context.Context, id string) (model.Product, bool, error) {
	p, err := g.c.V1Products.Retrieve(ctx, id, &stripe.ProductRetrieveParams{
		Expand: []*string{stripe.String("default_price")},
	})
	if err != nil {
		return model.Product{}, false, external(err)
	}
	d, ok := productFromStripe(p)
	return d, ok && p.Active, nil
}

func (g *StripeGateway) CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error) {
	params := &stripe.ProductCreateParams{
		Name: stripe.String(req.Name),
		DefaultPriceData: &stripe.ProductCreateDefaultPriceDataParams{
			Currency:   stripe.String(model.CurrencyVND),
			UnitAmount: stripe.Int64(req.Amount),
		},
		Expand: []*string{stripe.String("default_price")},
	}
	if req.Description != "" {
		params.Description = stripe.String(req.Description)
	}
	if req.Interval != nil {
		params.DefaultPriceData.Recurring = &stripe.ProductCreateDefaultPriceDataRecurringParams{Interval: req.Interval}
	}
	p, err := g.c.V1Products.Create(ctx, params)
	if err != nil {
		return model.Product{}, external(err)
	}
	d, _ := productFromStripe(p)
	return d, nil
}

// ArchiveProduct ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (g *StripeGateway) ArchiveProduct(ctx context.Context, id string) error {
	if _, err := g.c.V1Products.Update(ctx, id, &stripe.ProductUpdateParams{Active: stripe.Bool(false)}); err != nil {
		return external(err)
	}
	return nil
}

// productNames lấy tên sản phẩm theo id (dùng cho subscription, tránh expand quá 4 cấp).
func (g *StripeGateway) productNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}
	params := &stripe.ProductListParams{ListParams: listLimit(100), IDs: stripe.StringSlice(ids)}
	for p, err := range g.c.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		names[p.ID] = p.Name
	}
	return names, nil
}
```

- [ ] **Step 5: `internal/gateway/checkout.go`**

```go
package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func (g *StripeGateway) CreateCheckoutSession(ctx context.Context, p model.SessionParams) (model.Session, error) {
	line := &stripe.CheckoutSessionCreateLineItemParams{Quantity: stripe.Int64(1)}
	if p.PriceID != "" {
		line.Price = stripe.String(p.PriceID)
	} else {
		line.PriceData = &stripe.CheckoutSessionCreateLineItemPriceDataParams{
			Currency:    stripe.String(model.CurrencyVND), // VND là zero-decimal: amount = số đồng
			UnitAmount:  stripe.Int64(p.Amount),
			ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(p.Name)},
		}
	}
	sess, err := g.c.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode:                stripe.String(p.Mode),
		Customer:            stripe.String(p.CustomerID),
		ClientReferenceID:   stripe.String(p.OrderID),
		Metadata:            map[string]string{"order_id": p.OrderID},
		AllowPromotionCodes: stripe.Bool(true),
		SuccessURL:          stripe.String(p.SuccessURL),
		CancelURL:           stripe.String(p.CancelURL),
		LineItems:           []*stripe.CheckoutSessionCreateLineItemParams{line},
	})
	if err != nil {
		return model.Session{}, external(err)
	}
	return model.Session{ID: sess.ID, URL: sess.URL}, nil
}
```

- [ ] **Step 6: `internal/gateway/payments.go`**

```go
package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func paymentFromStripe(pi *stripe.PaymentIntent, refunds []*stripe.Refund) model.PaymentDetail {
	d := model.PaymentDetail{Status: string(pi.Status), Refunds: []model.Refund{}}
	if pi.LastPaymentError != nil && pi.LastPaymentError.Msg != "" {
		d.FailureMessage = ptr(pi.LastPaymentError.Msg)
	}
	if ch := pi.LatestCharge; ch != nil {
		d.AmountRefunded = ch.AmountRefunded
		if ch.ReceiptURL != "" {
			d.ReceiptURL = ptr(ch.ReceiptURL)
		}
		if ch.FailureMessage != "" {
			d.FailureMessage = ptr(ch.FailureMessage)
		}
		if pm := ch.PaymentMethodDetails; pm != nil && pm.Card != nil {
			d.CardBrand = ptr(string(pm.Card.Brand))
			d.CardLast4 = ptr(pm.Card.Last4)
		}
	}
	for _, rf := range refunds {
		d.Refunds = append(d.Refunds, model.Refund{ID: rf.ID, Amount: rf.Amount, Status: string(rf.Status), Created: unixTime(rf.Created)})
	}
	return d
}

func (g *StripeGateway) PaymentDetail(ctx context.Context, paymentIntentID string) (model.PaymentDetail, error) {
	pi, err := g.c.V1PaymentIntents.Retrieve(ctx, paymentIntentID, &stripe.PaymentIntentRetrieveParams{
		Expand: []*string{stripe.String("latest_charge")},
	})
	if err != nil {
		return model.PaymentDetail{}, external(err)
	}
	var refunds []*stripe.Refund
	params := &stripe.RefundListParams{ListParams: listLimit(20), PaymentIntent: stripe.String(paymentIntentID)}
	for rf, err := range g.c.V1Refunds.List(ctx, params).All(ctx) {
		if err != nil {
			return model.PaymentDetail{}, external(err)
		}
		refunds = append(refunds, rf)
	}
	return paymentFromStripe(pi, refunds), nil
}

func (g *StripeGateway) Refund(ctx context.Context, paymentIntentID string, amount int64) error {
	if _, err := g.c.V1Refunds.Create(ctx, &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(paymentIntentID),
		Amount:        stripe.Int64(amount),
	}); err != nil {
		return external(err)
	}
	return nil
}
```

- [ ] **Step 7: `internal/gateway/subscriptions.go`**

```go
package gateway

import (
	"context"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

// Ở API version mới, current_period_end nằm ở subscription item.
func subscriptionFromStripe(s *stripe.Subscription, names map[string]string) model.Subscription {
	d := model.Subscription{ID: s.ID, Status: string(s.Status), CancelAtPeriodEnd: s.CancelAtPeriodEnd}
	if s.Items == nil || len(s.Items.Data) == 0 {
		return d
	}
	it := s.Items.Data[0]
	if it.CurrentPeriodEnd > 0 {
		d.CurrentPeriodEnd = ptr(unixTime(it.CurrentPeriodEnd))
	}
	if pr := it.Price; pr != nil {
		d.Amount, d.Currency = pr.UnitAmount, string(pr.Currency)
		if pr.Recurring != nil {
			d.Interval = string(pr.Recurring.Interval)
		}
		if pr.Product != nil {
			d.ProductName = names[pr.Product.ID]
		}
	}
	return d
}

func subProductIDs(subs []*stripe.Subscription) []string {
	var ids []string
	for _, s := range subs {
		if s.Items != nil && len(s.Items.Data) > 0 && s.Items.Data[0].Price != nil && s.Items.Data[0].Price.Product != nil {
			ids = append(ids, s.Items.Data[0].Price.Product.ID)
		}
	}
	return ids
}

func (g *StripeGateway) subscriptionsOut(ctx context.Context, subs []*stripe.Subscription) ([]model.Subscription, error) {
	names, err := g.productNames(ctx, subProductIDs(subs))
	if err != nil {
		return nil, err
	}
	out := []model.Subscription{}
	for _, s := range subs {
		out = append(out, subscriptionFromStripe(s, names))
	}
	return out, nil
}

func (g *StripeGateway) ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error) {
	params := &stripe.SubscriptionListParams{ListParams: listLimit(20), Customer: stripe.String(customerID), Status: stripe.String("all")}
	var subs []*stripe.Subscription
	for s, err := range g.c.V1Subscriptions.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		subs = append(subs, s)
	}
	return g.subscriptionsOut(ctx, subs)
}

func (g *StripeGateway) CancelSubscription(ctx context.Context, id string) (model.Subscription, error) {
	s, err := g.c.V1Subscriptions.Update(ctx, id, &stripe.SubscriptionUpdateParams{CancelAtPeriodEnd: stripe.Bool(true)})
	if err != nil {
		return model.Subscription{}, external(err)
	}
	out, err := g.subscriptionsOut(ctx, []*stripe.Subscription{s})
	if err != nil {
		return model.Subscription{}, err
	}
	return out[0], nil
}

func (g *StripeGateway) BillingPortalURL(ctx context.Context, customerID, returnURL string) (string, error) {
	sess, err := g.c.V1BillingPortalSessions.Create(ctx, &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(customerID),
		ReturnURL: stripe.String(returnURL),
	})
	if err != nil {
		return "", external(err)
	}
	return sess.URL, nil
}
```

- [ ] **Step 8: `internal/gateway/coupons.go`**

```go
package gateway

import (
	"context"
	"log"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func couponFromStripe(pc *stripe.PromotionCode) model.Coupon {
	d := model.Coupon{ID: pc.ID, Code: pc.Code}
	if pc.Promotion == nil || pc.Promotion.Coupon == nil {
		return d
	}
	c := pc.Promotion.Coupon
	d.Duration = string(c.Duration)
	if c.PercentOff > 0 {
		d.PercentOff = ptr(c.PercentOff)
	}
	if c.AmountOff > 0 {
		d.AmountOff = ptr(c.AmountOff)
		d.Currency = ptr(string(c.Currency))
	}
	if c.DurationInMonths > 0 {
		d.DurationInMonths = ptr(c.DurationInMonths)
	}
	return d
}

func (g *StripeGateway) ListCoupons(ctx context.Context) ([]model.Coupon, error) {
	params := &stripe.PromotionCodeListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.promotion.coupon")},
	}
	out := []model.Coupon{}
	for pc, err := range g.c.V1PromotionCodes.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		out = append(out, couponFromStripe(pc))
	}
	return out, nil
}

// CreateCoupon tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (g *StripeGateway) CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error) {
	cp := &stripe.CouponCreateParams{
		Name:             stripe.String(req.Code),
		Duration:         stripe.String(req.Duration),
		DurationInMonths: req.DurationInMonths,
		PercentOff:       req.PercentOff,
	}
	if req.AmountOff != nil {
		cp.AmountOff, cp.Currency = req.AmountOff, stripe.String(model.CurrencyVND)
	}
	coupon, err := g.c.V1Coupons.Create(ctx, cp)
	if err != nil {
		return model.Coupon{}, external(err)
	}
	pc, err := g.c.V1PromotionCodes.Create(ctx, &stripe.PromotionCodeCreateParams{
		Code:      stripe.String(req.Code),
		Promotion: &stripe.PromotionCodeCreatePromotionParams{Type: stripe.String("coupon"), Coupon: stripe.String(coupon.ID)},
		Expand:    []*string{stripe.String("promotion.coupon")},
	})
	if err != nil {
		// Mã trùng chẳng hạn: xoá coupon vừa tạo để không để rác.
		if _, derr := g.c.V1Coupons.Delete(ctx, coupon.ID, nil); derr != nil {
			log.Printf("delete orphan coupon %s: %v", coupon.ID, derr)
		}
		return model.Coupon{}, external(err)
	}
	return couponFromStripe(pc), nil
}
```

- [ ] **Step 9: `internal/gateway/balance.go`**

```go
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
```

- [ ] **Step 10: `internal/gateway/webhook.go`**

```go
package gateway

import (
	"encoding/json"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"

	"stripe-api/internal/model"
)

func (g *StripeGateway) ParseWebhook(payload []byte, signature string) (model.WebhookEvent, error) {
	event, err := webhook.ConstructEventWithOptions(payload, signature, g.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return model.WebhookEvent{}, model.Invalidf("chữ ký webhook không hợp lệ: %v", err)
	}
	ev := model.WebhookEvent{Type: string(event.Type)}
	switch ev.Type {
	case model.EventSessionCompleted, model.EventSessionAsyncSucceeded, model.EventSessionExpired, model.EventSessionAsyncFailed:
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
			return ev, model.Invalidf("payload không hợp lệ: %v", err)
		}
		ev.SessionID = sess.ID
		// completed nhưng chưa trả (thanh toán chậm) thì chờ async_payment_succeeded.
		// Mã giảm 100% cho payment_status = no_payment_required: vẫn tính là paid.
		ev.Unpaid = sess.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid
		if sess.PaymentIntent != nil && sess.PaymentIntent.ID != "" {
			ev.PaymentIntentID = ptr(sess.PaymentIntent.ID)
		}
		if sess.Subscription != nil && sess.Subscription.ID != "" {
			ev.SubscriptionID = ptr(sess.Subscription.ID)
		}
		ev.AmountTotal = sess.AmountTotal
	case model.EventChargeRefunded:
		var ch stripe.Charge
		if err := json.Unmarshal(event.Data.Raw, &ch); err != nil {
			return ev, model.Invalidf("payload không hợp lệ: %v", err)
		}
		if ch.PaymentIntent != nil {
			ev.ChargePaymentIntentID = ch.PaymentIntent.ID
		}
		ev.AmountRefunded = ch.AmountRefunded
	}
	return ev, nil
}
```

- [ ] **Step 11: Test, commit**

```bash
cd backend && gofmt -l internal; go vet ./... && go test ./internal/...
git add internal/gateway && git commit -m "refactor(api): add Stripe gateway returning model types" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
Expected: PASS (test mapping cũ + 4 test webhook).

---

### Task 4: `service` và test bằng fake

**Files:**
- Create: `backend/internal/service/{interfaces,checkout,order,webhook,catalog,billing}.go`
- Create: `backend/internal/service/fakes_test.go`, `checkout_test.go`, `order_test.go`, `webhook_test.go`

**Interfaces:**
- Consumes: `model.*`; chữ ký method của `repository.OrderRepository` và `gateway.StripeGateway` (Task 2, 3)
- Produces: `NewCheckoutService(OrderStore, PaymentGateway, frontendURL) *CheckoutService` với `Create(ctx, model.CheckoutRequest) (model.CheckoutResponse, error)`; `NewOrderService(OrderStore, PaymentGateway) *OrderService` với `List(ctx, customerID)`, `Get(ctx, id)`, `Payment(ctx, id)`, `Refund(ctx, id, model.RefundRequest) (model.Order, error)`; `NewWebhookService(OrderStore, PaymentGateway) *WebhookService` với `Handle(ctx, payload []byte, signature string) error`; `NewCatalogService(PaymentGateway) *CatalogService` với `ListCustomers, CreateCustomer, ListProducts, CreateProduct, ArchiveProduct, ListCoupons, CreateCoupon`; `NewBillingService(PaymentGateway, frontendURL) *BillingService` với `ListSubscriptions, CancelSubscription, PortalURL(ctx, model.PortalRequest) (string, error), Balance`

- [ ] **Step 1: `internal/service/interfaces.go`**

```go
package service

import (
	"context"

	"stripe-api/internal/model"
)

type OrderStore interface {
	Create(ctx context.Context, o model.NewOrder) (string, error)
	SetSession(ctx context.Context, id, sessionID string) error
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (model.Order, error)
	List(ctx context.Context, customerID string) ([]model.Order, error)
	MarkPaid(ctx context.Context, sessionID string, paymentIntentID, subscriptionID *string, amountPaid int64) error
	MarkExpired(ctx context.Context, sessionID string) error
	ApplyRefund(ctx context.Context, paymentIntentID string, refundedTotal int64) error
}

type PaymentGateway interface {
	ListCustomers(ctx context.Context) ([]model.Customer, error)
	CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error)
	ListProducts(ctx context.Context) ([]model.Product, error)
	GetProduct(ctx context.Context, id string) (model.Product, bool, error)
	CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error)
	ArchiveProduct(ctx context.Context, id string) error
	CreateCheckoutSession(ctx context.Context, p model.SessionParams) (model.Session, error)
	PaymentDetail(ctx context.Context, paymentIntentID string) (model.PaymentDetail, error)
	Refund(ctx context.Context, paymentIntentID string, amount int64) error
	ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error)
	CancelSubscription(ctx context.Context, id string) (model.Subscription, error)
	BillingPortalURL(ctx context.Context, customerID, returnURL string) (string, error)
	ListCoupons(ctx context.Context) ([]model.Coupon, error)
	CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error)
	Balance(ctx context.Context) (model.Balance, error)
	ParseWebhook(payload []byte, signature string) (model.WebhookEvent, error)
}
```

- [ ] **Step 2: Viết fake và test (TDD)**

`internal/service/fakes_test.go`:

```go
package service

import (
	"context"

	"stripe-api/internal/model"
)

type paidCall struct {
	sessionID   string
	pi, sub     *string
	amountPaid  int64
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
	product     model.Product
	sellable    bool
	productErr  error
	sessionErr  error
	sessions    []model.SessionParams
	refunds     []refundCall
	event       model.WebhookEvent
	parseErr    error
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
func i64(v int64) *int64    { return &v }
```

`internal/service/checkout_test.go`:

```go
package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func TestCheckoutCustomAmount(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	res, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", Amount: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if res.OrderID != "order-1" || res.URL == "" || store.sessions["order-1"] != "cs_1" {
		t.Fatalf("res %+v sessions %v", res, store.sessions)
	}
	o, p := store.created[0], gw.sessions[0]
	if o.Mode != model.ModePayment || o.Amount != 50000 || o.Currency != model.CurrencyVND || o.ProductID != nil {
		t.Fatalf("order %+v", o)
	}
	if p.Mode != model.ModePayment || p.PriceID != "" || p.Amount != 50000 || p.Name != "Thanh toán test" ||
		p.SuccessURL != "http://app/?order_id=order-1" || p.CancelURL != "http://app/?order_id=order-1&canceled=1" {
		t.Fatalf("session params %+v", p)
	}
}

func TestCheckoutRecurringProductUsesSubscriptionMode(t *testing.T) {
	store := newFakeStore()
	gw := &fakeGateway{sellable: true, product: model.Product{ID: "prod_2", Name: "Gói Pro", PriceID: "price_2", Amount: 99000, Currency: "vnd", Interval: str("month")}}
	if _, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", ProductID: "prod_2"}); err != nil {
		t.Fatal(err)
	}
	o, p := store.created[0], gw.sessions[0]
	if o.Mode != model.ModeSubscription || o.Amount != 99000 || o.Description != "Gói Pro" || o.ProductID == nil || *o.ProductID != "prod_2" {
		t.Fatalf("order %+v", o)
	}
	if p.Mode != model.ModeSubscription || p.PriceID != "price_2" || p.CustomerID != "cus_1" || p.OrderID != "order-1" {
		t.Fatalf("session params %+v", p)
	}
}

func TestCheckoutUnsellableProduct(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{sellable: false}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", ProductID: "prod_9"})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(store.created) != 0 {
		t.Fatalf("err %v created %v", err, store.created)
	}
}

func TestCheckoutInvalidRequest(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(), model.CheckoutRequest{Amount: 50000})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || ve.Msg != "chưa chọn khách hàng" || len(store.created) != 0 {
		t.Fatalf("err %v", err)
	}
}

func TestCheckoutDeletesOrderWhenStripeFails(t *testing.T) {
	store := newFakeStore()
	gw := &fakeGateway{sessionErr: &model.ExternalError{Msg: "No such customer"}}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_x", Amount: 50000})
	var ee *model.ExternalError
	if !errors.As(err, &ee) || len(store.deleted) != 1 || store.deleted[0] != "order-1" || len(store.sessions) != 0 {
		t.Fatalf("err %v deleted %v", err, store.deleted)
	}
}

func TestCheckoutStoreFailureIsInternal(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.createErr = errors.New("db down")
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", Amount: 50000})
	var ie *model.InternalError
	if !errors.As(err, &ie) || ie.Msg != "không lưu được đơn hàng" || len(gw.sessions) != 0 {
		t.Fatalf("err %v", err)
	}
}
```

`internal/service/order_test.go`:

```go
package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func paidOrder() model.Order {
	return model.Order{ID: "o1", Amount: 150000, AmountPaid: i64(135000), Status: model.StatusPaid,
		Mode: model.ModePayment, PaymentIntentID: str("pi_1")}
}

func TestRefundRemainingThenFull(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.orders["o1"] = paidOrder()
	svc := NewOrderService(store, gw)

	o, err := svc.Refund(context.Background(), "o1", model.RefundRequest{Amount: i64(35000)})
	if err != nil || o.RefundedAmount != 35000 || o.Status != model.StatusPaid {
		t.Fatalf("partial: %+v %v", o, err)
	}
	o, err = svc.Refund(context.Background(), "o1", model.RefundRequest{})
	if err != nil || o.RefundedAmount != 135000 || o.Status != model.StatusRefunded {
		t.Fatalf("rest: %+v %v", o, err)
	}
	if len(gw.refunds) != 2 || gw.refunds[1] != (refundCall{"pi_1", 100000}) {
		t.Fatalf("gateway refunds %v", gw.refunds)
	}
}

func TestRefundRejected(t *testing.T) {
	cases := map[string]func(*model.Order){
		"pending":      func(o *model.Order) { o.Status = model.StatusPending },
		"subscription": func(o *model.Order) { o.Mode = model.ModeSubscription },
		"refunded":     func(o *model.Order) { o.Status = model.StatusRefunded },
		"no intent":    func(o *model.Order) { o.PaymentIntentID = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			store, gw := newFakeStore(), &fakeGateway{}
			o := paidOrder()
			mutate(&o)
			store.orders["o1"] = o
			_, err := NewOrderService(store, gw).Refund(context.Background(), "o1", model.RefundRequest{})
			var ve *model.ValidationError
			if !errors.As(err, &ve) || len(gw.refunds) != 0 {
				t.Fatalf("err %v refunds %v", err, gw.refunds)
			}
		})
	}
}

func TestRefundTooMuch(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.orders["o1"] = paidOrder()
	_, err := NewOrderService(store, gw).Refund(context.Background(), "o1", model.RefundRequest{Amount: i64(135001)})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(gw.refunds) != 0 {
		t.Fatalf("err %v", err)
	}
}

func TestRefundUnknownOrder(t *testing.T) {
	_, err := NewOrderService(newFakeStore(), &fakeGateway{}).Refund(context.Background(), "nope", model.RefundRequest{})
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

func TestPaymentNotFoundForSubscription(t *testing.T) {
	store := newFakeStore()
	o := paidOrder()
	o.Mode = model.ModeSubscription
	store.orders["o1"] = o
	_, err := NewOrderService(store, &fakeGateway{}).Payment(context.Background(), "o1")
	var nf *model.NotFoundError
	if !errors.As(err, &nf) || nf.Msg != "đơn này chưa có thanh toán một lần trên Stripe" {
		t.Fatalf("err %v", err)
	}
}
```

`internal/service/webhook_test.go`:

```go
package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func TestWebhook(t *testing.T) {
	t.Run("completed marks paid", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionCompleted, SessionID: "cs_1", PaymentIntentID: str("pi_1"), AmountTotal: 135000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil {
			t.Fatal(err)
		}
		if len(store.paid) != 1 || store.paid[0].sessionID != "cs_1" || *store.paid[0].pi != "pi_1" || store.paid[0].sub != nil || store.paid[0].amountPaid != 135000 {
			t.Fatalf("paid %+v", store.paid)
		}
	})
	t.Run("unpaid completed is ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionCompleted, SessionID: "cs_1", Unpaid: true}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid) != 0 {
			t.Fatalf("err %v paid %v", err, store.paid)
		}
	})
	t.Run("async succeeded marks paid", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionAsyncSucceeded, SessionID: "cs_2", SubscriptionID: str("sub_1"), AmountTotal: 99000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid) != 1 || *store.paid[0].sub != "sub_1" {
			t.Fatalf("err %v paid %+v", err, store.paid)
		}
	})
	t.Run("expired and async failed mark expired", func(t *testing.T) {
		for _, typ := range []string{model.EventSessionExpired, model.EventSessionAsyncFailed} {
			store := newFakeStore()
			gw := &fakeGateway{event: model.WebhookEvent{Type: typ, SessionID: "cs_3"}}
			if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.expired) != 1 || store.expired[0] != "cs_3" {
				t.Fatalf("%s: err %v expired %v", typ, err, store.expired)
			}
		}
	})
	t.Run("charge refunded applies total", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventChargeRefunded, ChargePaymentIntentID: "pi_1", AmountRefunded: 35000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || store.refunds["pi_1"] != 35000 {
			t.Fatalf("err %v refunds %v", err, store.refunds)
		}
	})
	t.Run("charge without intent is ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventChargeRefunded, AmountRefunded: 1}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.refunds) != 0 {
			t.Fatalf("err %v refunds %v", err, store.refunds)
		}
	})
	t.Run("other events are ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: "customer.created"}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid)+len(store.expired)+len(store.refunds) != 0 {
			t.Fatalf("err %v", err)
		}
	})
	t.Run("parse error is returned", func(t *testing.T) {
		gw := &fakeGateway{parseErr: model.Invalid("chữ ký webhook không hợp lệ")}
		err := NewWebhookService(newFakeStore(), gw).Handle(context.Background(), nil, "")
		var ve *model.ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("err %v", err)
		}
	})
}
```

Run: `cd backend && go test ./internal/service/`
Expected: FAIL `undefined: NewCheckoutService` ...

- [ ] **Step 3: `internal/service/checkout.go`**

```go
package service

import (
	"context"
	"log"

	"stripe-api/internal/model"
)

const defaultItemName = "Thanh toán test"

type CheckoutService struct {
	orders      OrderStore
	payments    PaymentGateway
	frontendURL string
}

func NewCheckoutService(orders OrderStore, payments PaymentGateway, frontendURL string) *CheckoutService {
	return &CheckoutService{orders: orders, payments: payments, frontendURL: frontendURL}
}

// Create lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (s *CheckoutService) Create(ctx context.Context, req model.CheckoutRequest) (model.CheckoutResponse, error) {
	if err := req.Validate(); err != nil {
		return model.CheckoutResponse{}, err
	}
	order := model.NewOrder{Amount: req.Amount, Currency: model.CurrencyVND, Description: req.Description, CustomerID: req.CustomerID, Mode: model.ModePayment}
	params := model.SessionParams{CustomerID: req.CustomerID, Amount: req.Amount, Name: req.Description}
	if params.Name == "" {
		params.Name = defaultItemName
	}
	if req.ProductID != "" {
		p, sellable, err := s.payments.GetProduct(ctx, req.ProductID)
		if err != nil {
			return model.CheckoutResponse{}, err
		}
		if !sellable {
			return model.CheckoutResponse{}, model.Invalid("sản phẩm không còn bán")
		}
		if p.Interval != nil {
			order.Mode = model.ModeSubscription
		}
		order.Amount, order.Currency, order.Description, order.ProductID = p.Amount, p.Currency, p.Name, &p.ID
		params.PriceID = p.PriceID
	}

	id, err := s.orders.Create(ctx, order)
	if err != nil {
		return model.CheckoutResponse{}, model.Internal("không lưu được đơn hàng", err)
	}
	params.Mode, params.OrderID = order.Mode, id
	params.SuccessURL = s.frontendURL + "/?order_id=" + id
	params.CancelURL = params.SuccessURL + "&canceled=1"

	sess, err := s.payments.CreateCheckoutSession(ctx, params)
	if err != nil {
		// Stripe từ chối (vd. số tiền quá nhỏ, khách không tồn tại): bỏ đơn đi, không để rác trong danh sách.
		if derr := s.orders.Delete(ctx, id); derr != nil {
			log.Printf("delete order %s: %v", id, derr)
		}
		return model.CheckoutResponse{}, err
	}
	if err := s.orders.SetSession(ctx, id, sess.ID); err != nil {
		log.Printf("save session id: %v", err)
	}
	return model.CheckoutResponse{OrderID: id, URL: sess.URL}, nil
}
```

- [ ] **Step 4: `internal/service/order.go`**

```go
package service

import (
	"context"
	"errors"
	"log"

	"stripe-api/internal/model"
)

type OrderService struct {
	orders   OrderStore
	payments PaymentGateway
}

func NewOrderService(orders OrderStore, payments PaymentGateway) *OrderService {
	return &OrderService{orders: orders, payments: payments}
}

func (s *OrderService) List(ctx context.Context, customerID string) ([]model.Order, error) {
	orders, err := s.orders.List(ctx, customerID)
	if err != nil {
		return nil, model.Internal("không đọc được danh sách đơn", err)
	}
	return orders, nil
}

func (s *OrderService) Get(ctx context.Context, id string) (model.Order, error) {
	o, err := s.orders.Get(ctx, id)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return o, model.Internal("không đọc được đơn hàng", err)
	}
	return o, err
}

func (s *OrderService) Payment(ctx context.Context, id string) (model.PaymentDetail, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return model.PaymentDetail{}, err
	}
	if o.Mode != model.ModePayment || o.PaymentIntentID == nil {
		return model.PaymentDetail{}, model.NotFound("đơn này chưa có thanh toán một lần trên Stripe")
	}
	return s.payments.PaymentDetail(ctx, *o.PaymentIntentID)
}

func (s *OrderService) Refund(ctx context.Context, id string, req model.RefundRequest) (model.Order, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return o, err
	}
	if o.Mode != model.ModePayment || o.Status != model.StatusPaid || o.PaymentIntentID == nil {
		return o, model.Invalid("chỉ hoàn tiền được cho đơn thanh toán một lần đã trả")
	}
	amount, err := model.ResolveRefund(req.Amount, o.Paid(), o.RefundedAmount)
	if err != nil {
		return o, err
	}
	if err := s.payments.Refund(ctx, *o.PaymentIntentID, amount); err != nil {
		return o, err
	}
	if err := s.orders.ApplyRefund(ctx, *o.PaymentIntentID, o.RefundedAmount+amount); err != nil {
		log.Printf("save refund: %v", err) // webhook charge.refunded sẽ cập nhật lại
	}
	o, err = s.orders.Get(ctx, o.ID)
	if err != nil {
		return o, model.Internal("đã hoàn tiền nhưng không đọc lại được đơn", err)
	}
	return o, nil
}
```

- [ ] **Step 5: `internal/service/webhook.go`**

```go
package service

import (
	"context"
	"log"

	"stripe-api/internal/model"
)

type WebhookService struct {
	orders   OrderStore
	payments PaymentGateway
}

func NewWebhookService(orders OrderStore, payments PaymentGateway) *WebhookService {
	return &WebhookService{orders: orders, payments: payments}
}

// Handle: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (s *WebhookService) Handle(ctx context.Context, payload []byte, signature string) error {
	ev, err := s.payments.ParseWebhook(payload, signature)
	if err != nil {
		return err
	}
	switch ev.Type {
	case model.EventSessionExpired, model.EventSessionAsyncFailed:
		log.Printf("webhook %s → session %s: expired", ev.Type, ev.SessionID)
		return s.orders.MarkExpired(ctx, ev.SessionID)
	case model.EventSessionCompleted, model.EventSessionAsyncSucceeded:
		if ev.Unpaid {
			return nil
		}
		log.Printf("webhook %s → session %s: paid", ev.Type, ev.SessionID)
		return s.orders.MarkPaid(ctx, ev.SessionID, ev.PaymentIntentID, ev.SubscriptionID, ev.AmountTotal)
	case model.EventChargeRefunded:
		if ev.ChargePaymentIntentID == "" {
			return nil
		}
		log.Printf("webhook charge.refunded → %s: refunded %d", ev.ChargePaymentIntentID, ev.AmountRefunded)
		return s.orders.ApplyRefund(ctx, ev.ChargePaymentIntentID, ev.AmountRefunded)
	}
	return nil
}
```

- [ ] **Step 6: `internal/service/catalog.go`**

```go
package service

import (
	"context"

	"stripe-api/internal/model"
)

type CatalogService struct {
	payments PaymentGateway
}

func NewCatalogService(payments PaymentGateway) *CatalogService {
	return &CatalogService{payments: payments}
}

func (s *CatalogService) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	return s.payments.ListCustomers(ctx)
}

func (s *CatalogService) CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error) {
	if err := req.Validate(); err != nil {
		return model.Customer{}, err
	}
	return s.payments.CreateCustomer(ctx, req)
}

func (s *CatalogService) ListProducts(ctx context.Context) ([]model.Product, error) {
	return s.payments.ListProducts(ctx)
}

func (s *CatalogService) CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error) {
	if err := req.Validate(); err != nil {
		return model.Product{}, err
	}
	return s.payments.CreateProduct(ctx, req)
}

func (s *CatalogService) ArchiveProduct(ctx context.Context, id string) error {
	if !model.IsID(id, "prod_") {
		return model.Invalid("product id không hợp lệ")
	}
	return s.payments.ArchiveProduct(ctx, id)
}

func (s *CatalogService) ListCoupons(ctx context.Context) ([]model.Coupon, error) {
	return s.payments.ListCoupons(ctx)
}

func (s *CatalogService) CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error) {
	if err := req.Validate(); err != nil {
		return model.Coupon{}, err
	}
	return s.payments.CreateCoupon(ctx, req)
}
```

- [ ] **Step 7: `internal/service/billing.go`**

```go
package service

import (
	"context"

	"stripe-api/internal/model"
)

type BillingService struct {
	payments    PaymentGateway
	frontendURL string
}

func NewBillingService(payments PaymentGateway, frontendURL string) *BillingService {
	return &BillingService{payments: payments, frontendURL: frontendURL}
}

func (s *BillingService) ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error) {
	if !model.IsID(customerID, "cus_") {
		return nil, model.Invalid("chưa chọn khách hàng")
	}
	return s.payments.ListSubscriptions(ctx, customerID)
}

func (s *BillingService) CancelSubscription(ctx context.Context, id string) (model.Subscription, error) {
	if !model.IsID(id, "sub_") {
		return model.Subscription{}, model.Invalid("subscription id không hợp lệ")
	}
	return s.payments.CancelSubscription(ctx, id)
}

func (s *BillingService) PortalURL(ctx context.Context, req model.PortalRequest) (string, error) {
	if !model.IsID(req.CustomerID, "cus_") {
		return "", model.Invalid("chưa chọn khách hàng")
	}
	return s.payments.BillingPortalURL(ctx, req.CustomerID, s.frontendURL+"/#subscriptions")
}

func (s *BillingService) Balance(ctx context.Context) (model.Balance, error) {
	return s.payments.Balance(ctx)
}
```

- [ ] **Step 8: Test, commit**

```bash
cd backend && gofmt -w internal/service && go vet ./... && go test ./internal/...
git add internal/service && git commit -m "refactor(api): move business logic into internal/service with fake-based tests" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
Expected: PASS. Ngoài ra kiểm tra lúc biên dịch rằng `*repository.OrderRepository` và `*gateway.StripeGateway` thoả mãn interface: Task 5 gán chúng vào service trong `main.go`, nên sai chữ ký sẽ không build được.

---

### Task 5: `handler`, `cmd/server`, xoá code cũ

**Files:**
- Create: `backend/internal/handler/{handler,response,routes}.go`, `backend/internal/handler/handler_test.go`
- Create: `backend/cmd/server/main.go`
- Delete: `backend/{main,db,httpx,validate,validate_test,dto_test,orders,checkout,webhook,customers,products,subscriptions,coupons,balance}.go`

**Interfaces:**
- Consumes: các service ở Task 4
- Produces: `handler.Handler{Checkout, Orders, Webhook, Catalog, Billing}` với `Routes() http.Handler`

- [ ] **Step 1: Test handler (TDD)**

`internal/handler/handler_test.go`:

```go
package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"stripe-api/internal/model"
	"stripe-api/internal/service"
)

func TestWriteErrMapsErrorTypes(t *testing.T) {
	cases := []struct {
		err      error
		status   int
		wantBody string
	}{
		{model.Invalid("chưa chọn khách hàng"), 400, `{"error":"chưa chọn khách hàng"}`},
		{model.NotFound("không tìm thấy đơn hàng"), 404, `{"error":"không tìm thấy đơn hàng"}`},
		{&model.ExternalError{Msg: "No such customer: 'cus_x'", Err: errors.New("x")}, 502, `{"error":"Stripe: No such customer: 'cus_x'"}`},
		{model.Internal("không lưu được đơn hàng", errors.New("db")), 500, `{"error":"không lưu được đơn hàng"}`},
		{errors.New("boom"), 500, `{"error":"lỗi máy chủ"}`},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		writeErr(rec, c.err)
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.wantBody || rec.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%v: got %d %s", c.err, rec.Code, rec.Body.String())
		}
	}
}

func TestRoutesValidateBeforeCallingDependencies(t *testing.T) {
	h := &Handler{
		Checkout: service.NewCheckoutService(nil, nil, ""),
		Billing:  service.NewBillingService(nil, ""),
		Catalog:  service.NewCatalogService(nil),
	}
	routes := h.Routes()
	cases := []struct {
		method, path, body string
		status             int
		wantBody           string
	}{
		{"POST", "/api/checkout", `{"amount":50000}`, 400, `{"error":"chưa chọn khách hàng"}`},
		{"POST", "/api/checkout", `not json`, 400, `{"error":"body không phải JSON hợp lệ"}`},
		{"GET", "/api/subscriptions", ``, 400, `{"error":"chưa chọn khách hàng"}`},
		{"POST", "/api/subscriptions/abc/cancel", ``, 400, `{"error":"subscription id không hợp lệ"}`},
		{"DELETE", "/api/products/abc", ``, 400, `{"error":"product id không hợp lệ"}`},
		{"POST", "/api/customers", `{"email":"sai"}`, 400, `{"error":"email không hợp lệ"}`},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.wantBody {
			t.Errorf("%s %s: got %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

func TestWebhookBadSignatureIs400WithoutBody(t *testing.T) {
	h := &Handler{Webhook: service.NewWebhookService(nil, badSigGateway{})}
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest("POST", "/api/webhook", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

type badSigGateway struct{ service.PaymentGateway }

func (badSigGateway) ParseWebhook([]byte, string) (model.WebhookEvent, error) {
	return model.WebhookEvent{}, model.Invalid("chữ ký webhook không hợp lệ")
}
```

Run: `cd backend && mkdir -p internal/handler && go test ./internal/handler/`
Expected: FAIL `undefined: writeErr`, `undefined: Handler`.

- [ ] **Step 2: `internal/handler/response.go`**

```go
package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"stripe-api/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeErr(w http.ResponseWriter, err error) {
	var (
		ve *model.ValidationError
		nf *model.NotFoundError
		ee *model.ExternalError
		ie *model.InternalError
	)
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusBadRequest, ve.Msg)
	case errors.As(err, &nf):
		writeError(w, http.StatusNotFound, nf.Msg)
	case errors.As(err, &ee):
		log.Printf("stripe: %v", ee.Err)
		writeError(w, http.StatusBadGateway, ee.Error())
	case errors.As(err, &ie):
		log.Printf("%v", ie)
		writeError(w, http.StatusInternalServerError, ie.Msg)
	default:
		log.Printf("unexpected: %v", err)
		writeError(w, http.StatusInternalServerError, "lỗi máy chủ")
	}
}

func respond(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, status, v)
}

// decodeJSON đọc body vào v. Body rỗng được chấp nhận (validate sẽ bắt trường thiếu).
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "body không phải JSON hợp lệ")
		return false
	}
	return true
}
```

- [ ] **Step 3: `internal/handler/handler.go`**

```go
package handler

import (
	"errors"
	"io"
	"log"
	"net/http"

	"stripe-api/internal/model"
	"stripe-api/internal/service"
)

type Handler struct {
	Checkout *service.CheckoutService
	Orders   *service.OrderService
	Webhook  *service.WebhookService
	Catalog  *service.CatalogService
	Billing  *service.BillingService
}

// GET /api/customers
func (h *Handler) listCustomers(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListCustomers(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/customers
func (h *Handler) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req model.CustomerCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateCustomer(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// GET /api/products
func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListProducts(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/products
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req model.ProductCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateProduct(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// DELETE /api/products/{id}: ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (h *Handler) archiveProduct(w http.ResponseWriter, r *http.Request) {
	if err := h.Catalog.ArchiveProduct(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/checkout: lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (h *Handler) createCheckout(w http.ResponseWriter, r *http.Request) {
	var req model.CheckoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Checkout.Create(r.Context(), req)
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders?customer_id=
func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.List(r.Context(), r.URL.Query().Get("customer_id"))
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders/{id}
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.Get(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders/{id}/payment
func (h *Handler) getOrderPayment(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.Payment(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/orders/{id}/refund
func (h *Handler) refundOrder(w http.ResponseWriter, r *http.Request) {
	var req model.RefundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Orders.Refund(r.Context(), r.PathValue("id"), req)
	respond(w, http.StatusOK, out, err)
}

// GET /api/subscriptions?customer_id=
func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.ListSubscriptions(r.Context(), r.URL.Query().Get("customer_id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/subscriptions/{id}/cancel: huỷ ở cuối kỳ.
func (h *Handler) cancelSubscription(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.CancelSubscription(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/billing-portal
func (h *Handler) createBillingPortal(w http.ResponseWriter, r *http.Request) {
	var req model.PortalRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	url, err := h.Billing.PortalURL(r.Context(), req)
	respond(w, http.StatusOK, map[string]string{"url": url}, err)
}

// GET /api/coupons
func (h *Handler) listCoupons(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListCoupons(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/coupons: tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (h *Handler) createCoupon(w http.ResponseWriter, r *http.Request) {
	var req model.CouponCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateCoupon(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// GET /api/balance: số dư theo tiền tệ quyết toán của tài khoản (có thể là USD dù khách trả VND).
func (h *Handler) getBalance(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.Balance(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/webhook: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.Webhook.Handle(r.Context(), payload, r.Header.Get("Stripe-Signature"))
	var ve *model.ValidationError
	switch {
	case errors.As(err, &ve):
		log.Printf("webhook: %v", err)
		w.WriteHeader(http.StatusBadRequest)
	case err != nil:
		log.Printf("webhook: %v", err)
		w.WriteHeader(http.StatusInternalServerError) // Stripe sẽ gửi lại
	default:
		w.WriteHeader(http.StatusOK)
	}
}
```

- [ ] **Step 4: `internal/handler/routes.go`**

```go
package handler

import (
	"log"
	"net/http"
	"time"
)

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/customers", h.listCustomers)
	mux.HandleFunc("POST /api/customers", h.createCustomer)
	mux.HandleFunc("GET /api/products", h.listProducts)
	mux.HandleFunc("POST /api/products", h.createProduct)
	mux.HandleFunc("DELETE /api/products/{id}", h.archiveProduct)
	mux.HandleFunc("POST /api/checkout", h.createCheckout)
	mux.HandleFunc("GET /api/orders", h.listOrders)
	mux.HandleFunc("GET /api/orders/{id}", h.getOrder)
	mux.HandleFunc("GET /api/orders/{id}/payment", h.getOrderPayment)
	mux.HandleFunc("POST /api/orders/{id}/refund", h.refundOrder)
	mux.HandleFunc("GET /api/subscriptions", h.listSubscriptions)
	mux.HandleFunc("POST /api/subscriptions/{id}/cancel", h.cancelSubscription)
	mux.HandleFunc("POST /api/billing-portal", h.createBillingPortal)
	mux.HandleFunc("GET /api/coupons", h.listCoupons)
	mux.HandleFunc("POST /api/coupons", h.createCoupon)
	mux.HandleFunc("GET /api/balance", h.getBalance)
	mux.HandleFunc("POST /api/webhook", h.webhook)
	return logRequests(mux)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
```

- [ ] **Step 5: `cmd/server/main.go`**

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"stripe-api/internal/config"
	"stripe-api/internal/gateway"
	"stripe-api/internal/handler"
	"stripe-api/internal/repository"
	"stripe-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	db, err := repository.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	orders := repository.NewOrderRepository(db)
	payments := gateway.NewStripe(cfg.StripeSecretKey, cfg.StripeWebhookSecret)
	h := &handler.Handler{
		Checkout: service.NewCheckoutService(orders, payments, cfg.FrontendURL),
		Orders:   service.NewOrderService(orders, payments),
		Webhook:  service.NewWebhookService(orders, payments),
		Catalog:  service.NewCatalogService(payments),
		Billing:  service.NewBillingService(payments, cfg.FrontendURL),
	}

	addr := ":" + cfg.Port
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, h.Routes()))
}
```

- [ ] **Step 6: Xoá code cũ, build, test, commit**

```bash
cd backend
git rm -q main.go db.go httpx.go validate.go validate_test.go dto_test.go orders.go checkout.go webhook.go customers.go products.go subscriptions.go coupons.go balance.go
gofmt -l . ; go vet ./... && go test ./... && go build -o /tmp/stripe-api-server ./cmd/server
git add cmd internal/handler && git commit -m "refactor(api): add HTTP handler layer and cmd/server, remove flat main package" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```
Expected: `ls backend/*.go` không còn file nào; mọi test đều PASS.

---

### Task 6: Hồi quy, tài liệu, PR

**Files:**
- Modify: `README.md` (lệnh chạy và mô tả `backend/`), `memory/status.md`

- [ ] **Step 1: Chạy lại server mới** (dừng tiến trình cũ trên cổng 8080 do mình đã chạy, rồi chạy binary vừa build từ thư mục `backend/` để đọc `.env`)

- [ ] **Step 2: Hồi quy bằng curl.** Với mỗi lệnh, mã HTTP và các trường JSON phải giống bản cũ:

```bash
c(){ curl -s -w " [%{http_code}]\n" "$@"; }
c localhost:8080/api/customers | head -c 120                        # 200 có cus_...
c -XPOST localhost:8080/api/customers -d '{"email":"sai"}'           # 400 email không hợp lệ
c localhost:8080/api/products | head -c 120                          # 200
c -XPOST localhost:8080/api/products -d '{"name":"X","amount":1,"interval":"week"}'  # 400
c -XDELETE localhost:8080/api/products/abc                           # 400
c -XPOST localhost:8080/api/checkout -d '{"amount":50000}'           # 400 chưa chọn khách hàng
c -XPOST localhost:8080/api/checkout -d '{"customer_id":"cus_khongco","amount":50000}'  # 502 Stripe: No such customer
c -XPOST localhost:8080/api/checkout -d "{\"customer_id\":\"$C\",\"product_id\":\"$P2\"}" | head -c 80  # 200 url
c "localhost:8080/api/orders?customer_id=$C" | head -c 200           # 200
c localhost:8080/api/orders/00000000-0000-0000-0000-000000000000     # 404 không tìm thấy đơn hàng
c localhost:8080/api/orders/<đơn subscription>/payment               # 404 đơn này chưa có thanh toán ...
c localhost:8080/api/orders/<đơn áo đã trả>/payment | head -c 200    # 200 visa 4242
c -XPOST localhost:8080/api/orders/<đơn áo đã hoàn>/refund -d '{}'   # 400 chỉ hoàn tiền được ...
c "localhost:8080/api/subscriptions?customer_id=$C" | head -c 200    # 200 Gói Pro
c localhost:8080/api/subscriptions                                   # 400
c -XPOST localhost:8080/api/subscriptions/abc/cancel                 # 400
c -XPOST localhost:8080/api/billing-portal -d "{\"customer_id\":\"$C\"}" | head -c 60  # 200 url
c localhost:8080/api/coupons | head -c 120                           # 200
c -XPOST localhost:8080/api/coupons -d '{"code":"GIAM10","percent_off":10,"duration":"once"}'  # 502 mã trùng
c localhost:8080/api/balance | head -c 120                           # 200
c -XPOST localhost:8080/api/webhook -d '{}'                          # 400 không body
```
Sau đó cho phiên Checkout vừa tạo hết hạn bằng `stripe checkout sessions expire <cs_>`. Log server phải có `webhook checkout.session.expired → session ...: expired`, và đơn phải chuyển sang `expired`. Việc này xác nhận webhook đi qua đủ các lớp gateway → service → repository.

- [ ] **Step 3: Cập nhật README**

- Dòng `backend/` trong khối cấu trúc: `Go: cmd/server (entry point) and internal/{config, model, repository, gateway, service, handler}. The orders table is created and migrated on start.`
- Lệnh chạy: `cd backend && go run ./cmd/server`
- Mục "Changing the API": `Edit spec.yml, then the model, service and handler in backend/internal/, then run npm run gen:api ...`
- Thêm mục "Backend layout" (bảng 6 package và chiều phụ thuộc `handler → service → model`, service dùng interface `OrderStore`/`PaymentGateway`).

- [ ] **Step 4: Cập nhật `memory/status.md`.** Xoá task khỏi "Đang làm". Phần Backend ghi bố cục mới và test service/handler. Bỏ thiếu sót "package main phẳng".

- [ ] **Step 5: Commit, push, mở PR vào `develop`**

```bash
git add README.md memory/status.md memory/project-context.md
git commit -m "docs(api): document internal layout and update project memory" -m "Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
git push -u origin refactor/backend-internal-layout
gh pr create --base develop --title "refactor(api): layered internal/ layout for the Go backend" --body-file <body theo .github/PULL_REQUEST_TEMPLATE.md>
```
