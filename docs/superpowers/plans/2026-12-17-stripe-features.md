# Mở rộng Stripe sandbox: kế hoạch triển khai

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Thêm khách hàng, sản phẩm (một lần và định kỳ), subscription, mã giảm giá, hoàn tiền kèm chi tiết thanh toán, và số dư vào sandbox Stripe Checkout (Go + Supabase + React).

**Architecture:** `spec.yml` là hợp đồng chung: frontend sinh kiểu từ file này, còn backend viết theo nó. Dữ liệu mới đọc thẳng từ Stripe API. Supabase chỉ giữ `orders`, được thêm cột. Backend tách mỗi nhóm một file `.go`. Frontend là một trang React chia tab theo `location.hash`.

**Tech Stack:** Go 1.26, stripe-go v87.2.0 (`stripe.Client`, `V1*` services, `V1List.All` iterator), pgx v5, React 19, Vite 8, openapi-fetch 0.17, openapi-typescript 7.

**Spec:** `docs/superpowers/specs/2026-12-17-stripe-features-design.md`

## Global Constraints

- Tiền VND không có số lẻ: `amount` = số đồng. Mức tối đa là `99_999_999` (giới hạn 8 chữ số của Stripe).
- Không thêm dependency Go hay npm nào.
- Giao diện và thông báo lỗi viết bằng tiếng Việt. Lỗi trả về dạng `{"error": "..."}`: dữ liệu đầu vào sai trả 400, không tìm thấy trả 404, Stripe lỗi trả 502 với `"Stripe: <msg>"`.
- Danh sách lấy tối đa 50 bản ghi (riêng số dư lấy 20 giao dịch, subscription lấy 20), không phân trang (`ListParams{Limit, Single: true}`).
- Thư mục này **không phải git repo**: bỏ qua mọi bước commit. Điểm kiểm tra của mỗi task là `go test`, `go vet` và `npm run build`.
- Các handler đã đăng ký trong `main.go` phải luôn biên dịch được: một task không được để lại route trỏ vào hàm chưa có.

## Cấu trúc file

```
spec.yml                         hợp đồng API (Task 1)
backend/
  main.go                        route (Task 3, 4, 5, 6, 7)
  db.go                          schema + Order + scan (Task 3)
  httpx.go                       writeJSON/writeError/writeStripeError/decodeJSON/ptr/unixTime (Task 3)
  validate.go, validate_test.go  kiểm tra đầu vào thuần (Task 2)
  orders.go                      list/get/payment/refund (Task 3, 6)
  checkout.go                    tạo Checkout Session (Task 5)
  webhook.go                     webhook (Task 3 chuyển sang, Task 5 mở rộng)
  customers.go, products.go      (Task 4)
  subscriptions.go, coupons.go, balance.go (Task 7)
  dto_test.go                    test hàm chuyển object Stripe → API (Task 4, 6, 7)
frontend/src/
  api/client.ts                  export kiểu + errorText (Task 8)
  format.ts                      định dạng tiền/ngày (Task 8)
  App.tsx                        khung trang + tab (Task 8)
  components/CustomerPicker.tsx, ShopTab.tsx, Result.tsx, OrdersTab.tsx (Task 8)
  components/SubscriptionsTab.tsx, ProductsTab.tsx, CouponsTab.tsx, BalanceTab.tsx (Task 9)
  index.css (Task 8, 9)
README.md, backend/.env.example  (Task 10)
```

---

### Task 1: Hợp đồng API trong `spec.yml`

**Files:**
- Modify: `spec.yml` (thay toàn bộ)
- Modify: `frontend/src/App.tsx` (thêm nhãn `refunded` vào `STATUS_LABEL` để tsc vẫn qua)

**Interfaces:**
- Produces: các kiểu `components['schemas'][...]`: `Customer, CustomerCreate, Product, ProductCreate, CheckoutRequest, CheckoutResponse, Order, PaymentDetail, Refund, RefundRequest, Subscription, PortalRequest, UrlResponse, Coupon, CouponCreate, Money, BalanceTransaction, Balance, Error`. Tên trường JSON dùng snake_case như dưới đây, backend phải trả đúng.

- [ ] **Step 1: Thay `spec.yml`**

```yaml
openapi: 3.0.3
info:
  title: Stripe Checkout Sandbox API
  version: 2.0.0
  description: API để test Stripe ở test mode (VND). Khách hàng, sản phẩm, subscription, mã giảm giá và số dư đọc thẳng từ Stripe. Đơn hàng lưu ở Supabase.
servers:
  - url: http://localhost:8080
paths:
  /api/customers:
    get:
      operationId: listCustomers
      summary: 50 khách hàng gần nhất trên Stripe
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: array
                items: { $ref: '#/components/schemas/Customer' }
        '502': { $ref: '#/components/responses/Error' }
    post:
      operationId: createCustomer
      summary: Tạo khách hàng trên Stripe
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CustomerCreate' }
      responses:
        '201':
          description: Đã tạo
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Customer' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/products:
    get:
      operationId: listProducts
      summary: Sản phẩm đang bán (active, có giá mặc định)
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: array
                items: { $ref: '#/components/schemas/Product' }
        '502': { $ref: '#/components/responses/Error' }
    post:
      operationId: createProduct
      summary: Tạo sản phẩm kèm giá VND (một lần hoặc định kỳ)
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/ProductCreate' }
      responses:
        '201':
          description: Đã tạo
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Product' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/products/{id}:
    delete:
      operationId: archiveProduct
      summary: Ẩn sản phẩm (active=false). Stripe không cho xoá sản phẩm đã có giá.
      parameters:
        - { name: id, in: path, required: true, schema: { type: string } }
      responses:
        '204': { description: Đã ẩn }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/checkout:
    post:
      operationId: createCheckout
      summary: Tạo đơn hàng và Stripe Checkout Session
      description: Gửi `product_id` (sản phẩm định kỳ thì dùng mode subscription) hoặc `amount` (thanh toán một lần với số tiền tự nhập). Luôn cho nhập mã giảm giá.
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CheckoutRequest' }
      responses:
        '200':
          description: Tạo thành công, chuyển người dùng sang `url`
          content:
            application/json:
              schema: { $ref: '#/components/schemas/CheckoutResponse' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/orders:
    get:
      operationId: listOrders
      summary: 50 đơn hàng gần nhất
      parameters:
        - { name: customer_id, in: query, required: false, schema: { type: string } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: array
                items: { $ref: '#/components/schemas/Order' }
  /api/orders/{id}:
    get:
      operationId: getOrder
      summary: Xem một đơn hàng
      parameters:
        - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Order' }
        '404': { $ref: '#/components/responses/Error' }
  /api/orders/{id}/payment:
    get:
      operationId: getOrderPayment
      summary: Chi tiết thanh toán trên Stripe (thẻ, biên lai, hoàn tiền). Chỉ có với đơn mode payment đã trả.
      parameters:
        - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema: { $ref: '#/components/schemas/PaymentDetail' }
        '404': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/orders/{id}/refund:
    post:
      operationId: refundOrder
      summary: Hoàn tiền (không gửi amount thì hoàn phần còn lại). Chỉ cho đơn mode payment đang paid.
      parameters:
        - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/RefundRequest' }
      responses:
        '200':
          description: Đơn hàng sau khi hoàn
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Order' }
        '400': { $ref: '#/components/responses/Error' }
        '404': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/subscriptions:
    get:
      operationId: listSubscriptions
      summary: Subscription của một khách (mọi trạng thái)
      parameters:
        - { name: customer_id, in: query, required: true, schema: { type: string } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: array
                items: { $ref: '#/components/schemas/Subscription' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/subscriptions/{id}/cancel:
    post:
      operationId: cancelSubscription
      summary: Huỷ ở cuối kỳ (cancel_at_period_end=true)
      parameters:
        - { name: id, in: path, required: true, schema: { type: string } }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Subscription' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/billing-portal:
    post:
      operationId: createBillingPortal
      summary: Tạo phiên Stripe Billing Portal cho khách
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/PortalRequest' }
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema: { $ref: '#/components/schemas/UrlResponse' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/coupons:
    get:
      operationId: listCoupons
      summary: Mã giảm giá (promotion code) đang active
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                type: array
                items: { $ref: '#/components/schemas/Coupon' }
        '502': { $ref: '#/components/responses/Error' }
    post:
      operationId: createCoupon
      summary: Tạo coupon và promotion code
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/CouponCreate' }
      responses:
        '201':
          description: Đã tạo
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Coupon' }
        '400': { $ref: '#/components/responses/Error' }
        '502': { $ref: '#/components/responses/Error' }
  /api/balance:
    get:
      operationId: getBalance
      summary: Số dư tài khoản Stripe và 20 giao dịch gần nhất
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Balance' }
        '502': { $ref: '#/components/responses/Error' }
  /api/webhook:
    post:
      operationId: stripeWebhook
      summary: Nhận webhook từ Stripe (chỉ Stripe gọi, frontend không dùng)
      responses:
        '200': { description: Đã nhận }
        '400': { description: Chữ ký hoặc payload không hợp lệ }
components:
  responses:
    Error:
      description: Lỗi
      content:
        application/json:
          schema: { $ref: '#/components/schemas/Error' }
  schemas:
    Customer:
      type: object
      required: [id, name, email, created]
      properties:
        id: { type: string, example: cus_123 }
        name: { type: string }
        email: { type: string, description: Có thể rỗng với khách tạo ngoài app }
        created: { type: string, format: date-time }
    CustomerCreate:
      type: object
      required: [email]
      properties:
        name: { type: string, maxLength: 100 }
        email: { type: string, format: email }
    Interval:
      type: string
      enum: [day, week, month, year]
    Product:
      type: object
      required: [id, name, description, price_id, amount, currency, interval]
      properties:
        id: { type: string, example: prod_123 }
        name: { type: string }
        description: { type: string }
        price_id: { type: string }
        amount: { type: integer, format: int64, description: Đơn vị nhỏ nhất của currency (VND là đồng) }
        currency: { type: string, example: vnd }
        interval:
          allOf: [{ $ref: '#/components/schemas/Interval' }]
          nullable: true
          description: null là sản phẩm một lần
    ProductCreate:
      type: object
      required: [name, amount]
      properties:
        name: { type: string, minLength: 1, maxLength: 100 }
        description: { type: string, maxLength: 500 }
        amount: { type: integer, format: int64, minimum: 1, maximum: 99999999 }
        interval:
          type: string
          enum: [month, year]
          nullable: true
    CheckoutRequest:
      type: object
      required: [customer_id]
      properties:
        customer_id: { type: string, example: cus_123 }
        product_id: { type: string, description: Gửi cái này hoặc amount }
        amount:
          type: integer
          format: int64
          minimum: 1
          maximum: 99999999
          description: Số tiền VND (đơn vị đồng)
        description: { type: string, maxLength: 200 }
    CheckoutResponse:
      type: object
      required: [order_id, url]
      properties:
        order_id: { type: string, format: uuid }
        url: { type: string, description: Link trang thanh toán Stripe }
    Order:
      type: object
      required: [id, amount, currency, description, status, mode, stripe_session_id, customer_id, product_id, payment_intent_id, subscription_id, amount_paid, refunded_amount, created_at, paid_at]
      properties:
        id: { type: string, format: uuid }
        amount: { type: integer, format: int64, description: Giá gốc }
        currency: { type: string, example: vnd }
        description: { type: string }
        status: { type: string, enum: [pending, paid, expired, refunded] }
        mode: { type: string, enum: [payment, subscription] }
        stripe_session_id: { type: string, nullable: true }
        customer_id: { type: string, nullable: true }
        product_id: { type: string, nullable: true }
        payment_intent_id: { type: string, nullable: true }
        subscription_id: { type: string, nullable: true }
        amount_paid: { type: integer, format: int64, nullable: true, description: Số tiền thực trả sau mã giảm giá }
        refunded_amount: { type: integer, format: int64 }
        created_at: { type: string, format: date-time }
        paid_at: { type: string, format: date-time, nullable: true }
    Refund:
      type: object
      required: [id, amount, status, created]
      properties:
        id: { type: string }
        amount: { type: integer, format: int64 }
        status: { type: string }
        created: { type: string, format: date-time }
    PaymentDetail:
      type: object
      required: [status, card_brand, card_last4, receipt_url, failure_message, amount_refunded, refunds]
      properties:
        status: { type: string, description: Trạng thái PaymentIntent }
        card_brand: { type: string, nullable: true }
        card_last4: { type: string, nullable: true }
        receipt_url: { type: string, nullable: true }
        failure_message: { type: string, nullable: true }
        amount_refunded: { type: integer, format: int64 }
        refunds:
          type: array
          items: { $ref: '#/components/schemas/Refund' }
    RefundRequest:
      type: object
      properties:
        amount: { type: integer, format: int64, minimum: 1, description: Bỏ trống thì hoàn phần còn lại }
    Subscription:
      type: object
      required: [id, status, product_name, amount, currency, interval, current_period_end, cancel_at_period_end]
      properties:
        id: { type: string, example: sub_123 }
        status: { type: string, example: active }
        product_name: { type: string }
        amount: { type: integer, format: int64 }
        currency: { type: string }
        interval: { type: string }
        current_period_end: { type: string, format: date-time, nullable: true }
        cancel_at_period_end: { type: boolean }
    PortalRequest:
      type: object
      required: [customer_id]
      properties:
        customer_id: { type: string }
    UrlResponse:
      type: object
      required: [url]
      properties:
        url: { type: string }
    Coupon:
      type: object
      required: [id, code, percent_off, amount_off, currency, duration, duration_in_months]
      properties:
        id: { type: string, description: ID promotion code }
        code: { type: string, example: GIAM10 }
        percent_off: { type: number, nullable: true }
        amount_off: { type: integer, format: int64, nullable: true }
        currency: { type: string, nullable: true }
        duration: { type: string, enum: [once, forever, repeating] }
        duration_in_months: { type: integer, format: int64, nullable: true }
    CouponCreate:
      type: object
      required: [code, duration]
      properties:
        code: { type: string, pattern: '^[A-Za-z0-9_-]{3,30}$' }
        percent_off: { type: number, minimum: 0.01, maximum: 100 }
        amount_off: { type: integer, format: int64, minimum: 1, maximum: 99999999, description: VND }
        duration: { type: string, enum: [once, forever, repeating] }
        duration_in_months: { type: integer, format: int64, minimum: 1, maximum: 36 }
    Money:
      type: object
      required: [amount, currency]
      properties:
        amount: { type: integer, format: int64 }
        currency: { type: string }
    BalanceTransaction:
      type: object
      required: [id, type, amount, fee, net, currency, created, description]
      properties:
        id: { type: string }
        type: { type: string }
        amount: { type: integer, format: int64 }
        fee: { type: integer, format: int64 }
        net: { type: integer, format: int64 }
        currency: { type: string }
        created: { type: string, format: date-time }
        description: { type: string }
    Balance:
      type: object
      required: [available, pending, transactions]
      properties:
        available:
          type: array
          items: { $ref: '#/components/schemas/Money' }
        pending:
          type: array
          items: { $ref: '#/components/schemas/Money' }
        transactions:
          type: array
          items: { $ref: '#/components/schemas/BalanceTransaction' }
    Error:
      type: object
      required: [error]
      properties:
        error: { type: string }
```

- [ ] **Step 2: Sinh kiểu và chạy build để thấy lỗi**

Run: `cd frontend && npm run gen:api && npx tsc -b`
Expected: FAIL ở `App.tsx`: `Property 'refunded' is missing in type ... Record<...>`, và `api.POST('/api/checkout')` thiếu `customer_id`.

- [ ] **Step 3: Sửa tối thiểu `App.tsx` cho build qua (Task 8 sẽ viết lại file này)**

Trong `STATUS_LABEL` thêm `refunded: 'Đã hoàn tiền',`. Trong `BuyForm.buy()` đổi body thành:

```ts
body: { customer_id: '', amount, description: description.trim() || undefined },
```

- [ ] **Step 4: Chạy lại**

Run: `cd frontend && npx tsc -b`
Expected: PASS (không có lỗi).

---

### Task 2: Kiểm tra đầu vào thuần (`validate.go`)

**Files:**
- Create: `backend/validate.go`
- Create: `backend/validate_test.go`
- Modify: `backend/handlers.go` (xoá `const maxAmount` và `type checkoutRequest` khỏi file, vì đã chuyển sang `validate.go`; `createCheckout` cũ vẫn dùng được `req.Amount`, `req.Description`)

**Interfaces:**
- Produces:
  - `const maxAmount = 99_999_999`, `func validAmount(n int64) bool`
  - `type checkoutRequest struct{ CustomerID, ProductID string; Amount int64; Description string }` + `func (r *checkoutRequest) validate() error` (chuẩn hoá bằng TrimSpace)
  - `type customerRequest struct{ Name, Email string }` + `validate() error`
  - `type productRequest struct{ Name, Description string; Amount int64; Interval *string }` + `validate() error` (chuỗi rỗng → nil)
  - `type refundRequest struct{ Amount *int64 }`, `func resolveRefund(requested *int64, paid, refunded int64) (int64, error)`
  - `type couponRequest struct{ Code string; PercentOff *float64; AmountOff *int64; Duration string; DurationInMonths *int64 }` + `validate() error` (chuyển code thành chữ hoa)
  - `type portalRequest struct{ CustomerID string }`
  - `func isID(s, prefix string) bool`

- [ ] **Step 1: Viết test trước**

`backend/validate_test.go`:

```go
package main

import (
	"strings"
	"testing"
)

func i64(v int64) *int64       { return &v }
func f64(v float64) *float64   { return &v }
func str(v string) *string     { return &v }

func TestCheckoutRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     checkoutRequest
		wantErr bool
	}{
		{"amount ok", checkoutRequest{CustomerID: "cus_1", Amount: 50000}, false},
		{"product ok", checkoutRequest{CustomerID: " cus_1 ", ProductID: "prod_1"}, false},
		{"no customer", checkoutRequest{Amount: 50000}, true},
		{"bad customer", checkoutRequest{CustomerID: "abc", Amount: 50000}, true},
		{"both product and amount", checkoutRequest{CustomerID: "cus_1", ProductID: "prod_1", Amount: 1}, true},
		{"bad product id", checkoutRequest{CustomerID: "cus_1", ProductID: "abc"}, true},
		{"amount zero", checkoutRequest{CustomerID: "cus_1"}, true},
		{"amount too big", checkoutRequest{CustomerID: "cus_1", Amount: 100_000_000}, true},
		{"description too long", checkoutRequest{CustomerID: "cus_1", Amount: 1, Description: strings.Repeat("á", 201)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestCustomerRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     customerRequest
		wantErr bool
	}{
		{"ok", customerRequest{Name: "An", Email: "an@example.com"}, false},
		{"no name ok", customerRequest{Email: " an@example.com "}, false},
		{"no email", customerRequest{Name: "An"}, true},
		{"bad email", customerRequest{Email: "an@"}, true},
		{"display-name email rejected", customerRequest{Email: "An <an@example.com>"}, true},
		{"name too long", customerRequest{Name: strings.Repeat("a", 101), Email: "a@b.co"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestProductRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     productRequest
		wantErr bool
	}{
		{"one-time", productRequest{Name: "Áo", Amount: 150000}, false},
		{"monthly", productRequest{Name: "Gói", Amount: 99000, Interval: str("month")}, false},
		{"yearly", productRequest{Name: "Gói", Amount: 990000, Interval: str("year")}, false},
		{"empty interval means one-time", productRequest{Name: "Áo", Amount: 1, Interval: str("")}, false},
		{"weekly rejected", productRequest{Name: "Gói", Amount: 1, Interval: str("week")}, true},
		{"no name", productRequest{Name: "  ", Amount: 1}, true},
		{"amount zero", productRequest{Name: "Áo"}, true},
		{"amount too big", productRequest{Name: "Áo", Amount: maxAmount + 1}, true},
		{"description too long", productRequest{Name: "Áo", Amount: 1, Description: strings.Repeat("a", 501)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := productRequest{Name: "Áo", Amount: 1, Interval: str("")}
	_ = r.validate()
	if r.Interval != nil {
		t.Fatalf("empty interval should be normalized to nil, got %q", *r.Interval)
	}
}

func TestResolveRefund(t *testing.T) {
	cases := []struct {
		name      string
		requested *int64
		paid      int64
		refunded  int64
		want      int64
		wantErr   bool
	}{
		{"full when empty", nil, 50000, 0, 50000, false},
		{"remaining when empty", nil, 50000, 20000, 30000, false},
		{"partial", i64(10000), 50000, 0, 10000, false},
		{"exact remaining", i64(30000), 50000, 20000, 30000, false},
		{"more than remaining", i64(30001), 50000, 20000, 0, true},
		{"zero", i64(0), 50000, 0, 0, true},
		{"already fully refunded", nil, 50000, 50000, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := resolveRefund(c.requested, c.paid, c.refunded)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if got != c.want {
				t.Fatalf("got %d, want %d", got, c.want)
			}
		})
	}
}

func TestCouponRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     couponRequest
		wantErr bool
	}{
		{"percent once", couponRequest{Code: "giam10", PercentOff: f64(10), Duration: "once"}, false},
		{"amount forever", couponRequest{Code: "BOT20K", AmountOff: i64(20000), Duration: "forever"}, false},
		{"repeating 3 months", couponRequest{Code: "BA-THANG", PercentOff: f64(50), Duration: "repeating", DurationInMonths: i64(3)}, false},
		{"neither off", couponRequest{Code: "ABC", Duration: "once"}, true},
		{"both off", couponRequest{Code: "ABC", PercentOff: f64(10), AmountOff: i64(1), Duration: "once"}, true},
		{"percent over 100", couponRequest{Code: "ABC", PercentOff: f64(101), Duration: "once"}, true},
		{"percent zero", couponRequest{Code: "ABC", PercentOff: f64(0), Duration: "once"}, true},
		{"amount too big", couponRequest{Code: "ABC", AmountOff: i64(maxAmount + 1), Duration: "once"}, true},
		{"bad duration", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "weekly"}, true},
		{"repeating without months", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "repeating"}, true},
		{"months without repeating", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "once", DurationInMonths: i64(2)}, true},
		{"months over 36", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "repeating", DurationInMonths: i64(37)}, true},
		{"code too short", couponRequest{Code: "AB", PercentOff: f64(10), Duration: "once"}, true},
		{"code with space", couponRequest{Code: "GIAM 10", PercentOff: f64(10), Duration: "once"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := couponRequest{Code: " giam10 ", PercentOff: f64(10), Duration: "once"}
	if err := r.validate(); err != nil || r.Code != "GIAM10" {
		t.Fatalf("code should be trimmed and uppercased, got %q (err %v)", r.Code, err)
	}
}
```

- [ ] **Step 2: Chạy test để thấy lỗi**

Run: `cd backend && go test ./...`
Expected: FAIL: `undefined: customerRequest`, `undefined: resolveRefund`, ...

- [ ] **Step 3: Viết `backend/validate.go`**

```go
package main

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

const maxAmount = 99_999_999 // giới hạn 8 chữ số của Stripe

func validAmount(n int64) bool { return n >= 1 && n <= maxAmount }

func isID(s, prefix string) bool { return strings.HasPrefix(s, prefix) && len(s) > len(prefix) }

func tooLong(s string, max int) bool { return len([]rune(s)) > max }

var errAmount = errors.New("số tiền phải từ 1 đến 99.999.999 VND")

type checkoutRequest struct {
	CustomerID  string `json:"customer_id"`
	ProductID   string `json:"product_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

func (r *checkoutRequest) validate() error {
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.ProductID = strings.TrimSpace(r.ProductID)
	r.Description = strings.TrimSpace(r.Description)
	if !isID(r.CustomerID, "cus_") {
		return errors.New("chưa chọn khách hàng")
	}
	if r.ProductID != "" {
		if r.Amount != 0 {
			return errors.New("chỉ gửi product_id hoặc amount, không gửi cả hai")
		}
		if !isID(r.ProductID, "prod_") {
			return errors.New("product_id không hợp lệ")
		}
		return nil
	}
	if !validAmount(r.Amount) {
		return errAmount
	}
	if tooLong(r.Description, 200) {
		return errors.New("mô tả tối đa 200 ký tự")
	}
	return nil
}

type customerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r *customerRequest) validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
	if tooLong(r.Name, 100) {
		return errors.New("tên tối đa 100 ký tự")
	}
	addr, err := mail.ParseAddress(r.Email)
	if err != nil || addr.Address != r.Email {
		return errors.New("email không hợp lệ")
	}
	return nil
}

type productRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Amount      int64   `json:"amount"`
	Interval    *string `json:"interval"`
}

func (r *productRequest) validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	if r.Interval != nil && *r.Interval == "" {
		r.Interval = nil
	}
	if r.Name == "" || tooLong(r.Name, 100) {
		return errors.New("tên sản phẩm phải có, tối đa 100 ký tự")
	}
	if tooLong(r.Description, 500) {
		return errors.New("mô tả tối đa 500 ký tự")
	}
	if !validAmount(r.Amount) {
		return errAmount
	}
	if r.Interval != nil && *r.Interval != "month" && *r.Interval != "year" {
		return errors.New("chu kỳ chỉ được là month hoặc year")
	}
	return nil
}

type refundRequest struct {
	Amount *int64 `json:"amount"`
}

// resolveRefund trả số tiền sẽ hoàn: bỏ trống thì hoàn phần còn lại.
func resolveRefund(requested *int64, paid, refunded int64) (int64, error) {
	remaining := paid - refunded
	if remaining <= 0 {
		return 0, errors.New("đơn đã được hoàn hết")
	}
	if requested == nil {
		return remaining, nil
	}
	if *requested < 1 || *requested > remaining {
		return 0, fmt.Errorf("số tiền hoàn phải từ 1 đến %d", remaining)
	}
	return *requested, nil
}

var couponCode = regexp.MustCompile(`^[A-Z0-9_-]{3,30}$`)

type couponRequest struct {
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func (r *couponRequest) validate() error {
	r.Code = strings.ToUpper(strings.TrimSpace(r.Code))
	if !couponCode.MatchString(r.Code) {
		return errors.New("mã gồm 3–30 ký tự: chữ, số, - hoặc _")
	}
	if (r.PercentOff == nil) == (r.AmountOff == nil) {
		return errors.New("chọn đúng một kiểu giảm: phần trăm hoặc số tiền")
	}
	if r.PercentOff != nil && (*r.PercentOff <= 0 || *r.PercentOff > 100) {
		return errors.New("phần trăm giảm phải lớn hơn 0 và tối đa 100")
	}
	if r.AmountOff != nil && !validAmount(*r.AmountOff) {
		return errAmount
	}
	switch r.Duration {
	case "repeating":
		if r.DurationInMonths == nil || *r.DurationInMonths < 1 || *r.DurationInMonths > 36 {
			return errors.New("số tháng áp dụng phải từ 1 đến 36")
		}
	case "once", "forever":
		if r.DurationInMonths != nil {
			return errors.New("chỉ ghi số tháng khi chọn áp dụng N tháng")
		}
	default:
		return errors.New("thời hạn chỉ được là once, forever hoặc repeating")
	}
	return nil
}

type portalRequest struct {
	CustomerID string `json:"customer_id"`
}
```

Xoá `const maxAmount = ...` và khối `type checkoutRequest struct {...}` trong `backend/handlers.go`.

- [ ] **Step 4: Chạy test**

Run: `cd backend && go test ./... && go vet ./...`
Expected: PASS.

---

### Task 3: Cột mới trong DB, tách `handlers.go`, lọc đơn theo khách

**Files:**
- Modify: `backend/db.go` (thay toàn bộ)
- Create: `backend/httpx.go`, `backend/orders.go`, `backend/webhook.go`, `backend/checkout.go`
- Delete: `backend/handlers.go`
- Modify: `backend/main.go` (không đổi route trong task này)

**Interfaces:**
- Consumes: `checkoutRequest`, `maxAmount` (Task 2)
- Produces:
  - `type Order` có thêm `CustomerID, ProductID, PaymentIntentID, SubscriptionID *string; Mode string; AmountPaid *int64; RefundedAmount int64`
  - `const orderCols`, `func scanOrder(pgx.Row) (Order, error)`
  - `func (a *App) loadOrder(ctx, id string) (Order, error)`, `func (a *App) orderOr404(w, r) (Order, bool)`
  - `const refundSQL` (tham số `$1` = tổng tiền đã hoàn, `$2` = payment_intent_id)
  - `writeJSON, writeError, writeStripeError(w, op string, err error), decodeJSON(w, r, v any) bool, ptr[T](v T) *T, unixTime(int64) time.Time`

- [ ] **Step 1: Thay `backend/db.go`**

```go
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
```

- [ ] **Step 2: Tạo `backend/httpx.go`**

```go
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeStripeError trả 502 kèm thông báo Stripe (vd. số tiền dưới mức tối thiểu, portal chưa cấu hình).
func writeStripeError(w http.ResponseWriter, op string, err error) {
	msg := err.Error()
	var se *stripe.Error
	if errors.As(err, &se) && se.Msg != "" {
		msg = se.Msg
	}
	log.Printf("stripe %s: %v", op, err)
	writeError(w, http.StatusBadGateway, "Stripe: "+msg)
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

func ptr[T any](v T) *T { return &v }

func unixTime(sec int64) time.Time { return time.Unix(sec, 0).UTC() }

func listLimit(n int64) stripe.ListParams { return stripe.ListParams{Limit: stripe.Int64(n), Single: true} }
```

- [ ] **Step 3: Tạo `backend/orders.go`**

```go
package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (a *App) loadOrder(ctx context.Context, id string) (Order, error) {
	return scanOrder(a.db.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id::text = $1`, id))
}

func (a *App) orderOr404(w http.ResponseWriter, r *http.Request) (Order, bool) {
	o, err := a.loadOrder(r.Context(), r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "không tìm thấy đơn hàng")
		return o, false
	}
	if err != nil {
		log.Printf("get order: %v", err)
		writeError(w, http.StatusInternalServerError, "không đọc được đơn hàng")
		return o, false
	}
	return o, true
}

// GET /api/orders?customer_id=
func (a *App) listOrders(w http.ResponseWriter, r *http.Request) {
	q := `SELECT ` + orderCols + ` FROM orders`
	var args []any
	if c := r.URL.Query().Get("customer_id"); c != "" {
		q += ` WHERE customer_id = $1`
		args = append(args, c)
	}
	rows, err := a.db.Query(r.Context(), q+` ORDER BY created_at DESC LIMIT 50`, args...)
	if err != nil {
		log.Printf("list orders: %v", err)
		writeError(w, http.StatusInternalServerError, "không đọc được danh sách đơn")
		return
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			log.Printf("scan order: %v", err)
			writeError(w, http.StatusInternalServerError, "không đọc được danh sách đơn")
			return
		}
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

// GET /api/orders/{id}
func (a *App) getOrder(w http.ResponseWriter, r *http.Request) {
	if o, ok := a.orderOr404(w, r); ok {
		writeJSON(w, http.StatusOK, o)
	}
}
```

- [ ] **Step 4: Chuyển webhook sang `backend/webhook.go` (giữ nguyên hành vi, Task 5 mới mở rộng)**

Copy nguyên hàm `func (a *App) webhook(...)` từ `handlers.go` sang `backend/webhook.go` với import:

```go
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)
```

- [ ] **Step 5: Chuyển checkout sang `backend/checkout.go` (giữ nguyên hành vi)**

Copy nguyên hàm `createCheckout` từ `handlers.go` sang `backend/checkout.go`. Thay khối decode và các kiểm tra số tiền/mô tả bằng:

```go
	var req checkoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Description = strings.TrimSpace(req.Description)
	if !validAmount(req.Amount) {
		writeError(w, http.StatusBadRequest, errAmount.Error())
		return
	}
```

Thay khối xử lý lỗi Stripe bằng:

```go
	if err != nil {
		// Stripe từ chối (vd. số tiền quá nhỏ): bỏ đơn đi, không để rác trong danh sách.
		_, _ = a.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
		writeStripeError(w, "create session", err)
		return
	}
```

Import: `"log"`, `"net/http"`, `"strings"`, `"github.com/stripe/stripe-go/v87"`.

- [ ] **Step 6: Xoá `backend/handlers.go`, build và test**

Run: `cd backend && rm handlers.go && go vet ./... && go test ./...`
Expected: PASS.

- [ ] **Step 7: Chạy thử với DB thật**

Khởi động lại backend (`go run .`). Lần chạy này sẽ thêm cột vào DB.
Run: `curl -s localhost:8080/api/orders | head -c 400; curl -s 'localhost:8080/api/orders?customer_id=cus_none'`
Expected: đơn cũ có `"mode":"payment","refunded_amount":0,"customer_id":null`. Lọc theo khách không có thì trả `[]`.

---

### Task 4: Khách hàng và sản phẩm

**Files:**
- Create: `backend/customers.go`, `backend/products.go`, `backend/dto_test.go`
- Modify: `backend/main.go` (route)

**Interfaces:**
- Consumes: `customerRequest`, `productRequest`, `isID` (Task 2); `decodeJSON`, `writeStripeError`, `ptr`, `unixTime`, `listLimit` (Task 3)
- Produces:
  - `type Customer struct{ ID, Name, Email string; Created time.Time }`
  - `type Product struct{ ID, Name, Description, PriceID string; Amount int64; Currency string; Interval *string }`
  - `func productDTO(p *stripe.Product) (Product, bool)` (false nếu không có giá mặc định đã expand)
  - `func (a *App) productNames(ctx, ids []string) (map[string]string, error)`
  - handler `listCustomers, createCustomer, listProducts, createProduct, archiveProduct`

- [ ] **Step 1: Viết test cho `productDTO`**

`backend/dto_test.go`:

```go
package main

import (
	"testing"

	"github.com/stripe/stripe-go/v87"
)

func TestProductDTO(t *testing.T) {
	oneTime := &stripe.Product{ID: "prod_1", Name: "Áo", Description: "Cotton", DefaultPrice: &stripe.Price{
		ID: "price_1", UnitAmount: 150000, Currency: "vnd"}}
	got, ok := productDTO(oneTime)
	if !ok || got.ID != "prod_1" || got.PriceID != "price_1" || got.Amount != 150000 || got.Currency != "vnd" || got.Interval != nil {
		t.Fatalf("one-time: got %+v ok=%v", got, ok)
	}

	monthly := &stripe.Product{ID: "prod_2", Name: "Gói", DefaultPrice: &stripe.Price{
		ID: "price_2", UnitAmount: 99000, Currency: "vnd", Recurring: &stripe.PriceRecurring{Interval: "month"}}}
	got, ok = productDTO(monthly)
	if !ok || got.Interval == nil || *got.Interval != "month" {
		t.Fatalf("monthly: got %+v ok=%v", got, ok)
	}

	if _, ok := productDTO(&stripe.Product{ID: "prod_3"}); ok {
		t.Fatal("product without default price should be skipped")
	}
	if _, ok := productDTO(&stripe.Product{ID: "prod_4", DefaultPrice: &stripe.Price{ID: "price_4"}}); ok {
		t.Fatal("unexpanded default price should be skipped")
	}
}
```

- [ ] **Step 2: Chạy test để thấy lỗi**

Run: `cd backend && go test ./...`
Expected: FAIL `undefined: productDTO`.

- [ ] **Step 3: Tạo `backend/customers.go`**

```go
package main

import (
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

type Customer struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

func customerDTO(c *stripe.Customer) Customer {
	return Customer{ID: c.ID, Name: c.Name, Email: c.Email, Created: unixTime(c.Created)}
}

// GET /api/customers
func (a *App) listCustomers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	out := []Customer{}
	for c, err := range a.stripe.V1Customers.List(ctx, &stripe.CustomerListParams{ListParams: listLimit(50)}).All(ctx) {
		if err != nil {
			writeStripeError(w, "list customers", err)
			return
		}
		out = append(out, customerDTO(c))
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/customers
func (a *App) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req customerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params := &stripe.CustomerCreateParams{Email: stripe.String(req.Email)}
	if req.Name != "" {
		params.Name = stripe.String(req.Name)
	}
	c, err := a.stripe.V1Customers.Create(r.Context(), params)
	if err != nil {
		writeStripeError(w, "create customer", err)
		return
	}
	writeJSON(w, http.StatusCreated, customerDTO(c))
}
```

- [ ] **Step 4: Tạo `backend/products.go`**

```go
package main

import (
	"context"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	PriceID     string  `json:"price_id"`
	Amount      int64   `json:"amount"`
	Currency    string  `json:"currency"`
	Interval    *string `json:"interval"`
}

// productDTO cần default_price đã expand (có currency). Không có giá thì không bán được, nên bỏ qua.
func productDTO(p *stripe.Product) (Product, bool) {
	pr := p.DefaultPrice
	if pr == nil || pr.ID == "" || pr.Currency == "" {
		return Product{}, false
	}
	d := Product{ID: p.ID, Name: p.Name, Description: p.Description, PriceID: pr.ID, Amount: pr.UnitAmount, Currency: string(pr.Currency)}
	if pr.Recurring != nil {
		d.Interval = ptr(string(pr.Recurring.Interval))
	}
	return d, true
}

// GET /api/products
func (a *App) listProducts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := &stripe.ProductListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.default_price")},
	}
	out := []Product{}
	for p, err := range a.stripe.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list products", err)
			return
		}
		if d, ok := productDTO(p); ok {
			out = append(out, d)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/products
func (a *App) createProduct(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params := &stripe.ProductCreateParams{
		Name: stripe.String(req.Name),
		DefaultPriceData: &stripe.ProductCreateDefaultPriceDataParams{
			Currency:   stripe.String("vnd"),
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
	p, err := a.stripe.V1Products.Create(r.Context(), params)
	if err != nil {
		writeStripeError(w, "create product", err)
		return
	}
	d, _ := productDTO(p)
	writeJSON(w, http.StatusCreated, d)
}

// DELETE /api/products/{id}: ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (a *App) archiveProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isID(id, "prod_") {
		writeError(w, http.StatusBadRequest, "product id không hợp lệ")
		return
	}
	if _, err := a.stripe.V1Products.Update(r.Context(), id, &stripe.ProductUpdateParams{Active: stripe.Bool(false)}); err != nil {
		writeStripeError(w, "archive product", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// productNames lấy tên sản phẩm theo id (dùng cho subscription, tránh expand quá 4 cấp).
func (a *App) productNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}
	params := &stripe.ProductListParams{ListParams: listLimit(100), IDs: stripe.StringSlice(ids)}
	for p, err := range a.stripe.V1Products.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, err
		}
		names[p.ID] = p.Name
	}
	return names, nil
}
```

- [ ] **Step 5: Thêm route vào `backend/main.go`** (sau `mux := http.NewServeMux()`)

```go
	mux.HandleFunc("GET /api/customers", app.listCustomers)
	mux.HandleFunc("POST /api/customers", app.createCustomer)
	mux.HandleFunc("GET /api/products", app.listProducts)
	mux.HandleFunc("POST /api/products", app.createProduct)
	mux.HandleFunc("DELETE /api/products/{id}", app.archiveProduct)
```

- [ ] **Step 6: Test và chạy thử**

Run: `cd backend && go vet ./... && go test ./...` → PASS.
Khởi động lại backend, rồi:

```bash
curl -s -XPOST localhost:8080/api/customers -d '{"name":"Test A","email":"a@example.com"}'
curl -s -XPOST localhost:8080/api/customers -d '{"email":"sai"}'                       # 400
curl -s -XPOST localhost:8080/api/products -d '{"name":"Áo thun","amount":150000}'
curl -s -XPOST localhost:8080/api/products -d '{"name":"Gói Pro","amount":99000,"interval":"month"}'
curl -s localhost:8080/api/products
curl -s localhost:8080/api/customers
```
Expected: tạo khách trả `cus_...`. Sản phẩm một lần có `"interval":null`, gói Pro có `"interval":"month"`. Cả hai sản phẩm đều có trong danh sách.

---

### Task 5: Checkout theo khách/sản phẩm và webhook mới

**Files:**
- Modify: `backend/checkout.go` (thay toàn bộ)
- Modify: `backend/webhook.go` (thay toàn bộ)

**Interfaces:**
- Consumes: `checkoutRequest.validate` (Task 2), `productDTO` (Task 4), `refundSQL` (Task 3)
- Produces: đơn có `customer_id`, `product_id`, `mode`. Webhook ghi `payment_intent_id`, `subscription_id`, `amount_paid` và xử lý `charge.refunded`.

- [ ] **Step 1: Thay `backend/checkout.go`**

```go
package main

import (
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

// POST /api/checkout: lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (a *App) createCheckout(w http.ResponseWriter, r *http.Request) {
	var req checkoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()

	mode, currency, amount, desc := "payment", "vnd", req.Amount, req.Description
	var productID *string
	var line *stripe.CheckoutSessionCreateLineItemParams
	if req.ProductID != "" {
		p, err := a.stripe.V1Products.Retrieve(ctx, req.ProductID, &stripe.ProductRetrieveParams{
			Expand: []*string{stripe.String("default_price")},
		})
		if err != nil {
			writeStripeError(w, "get product", err)
			return
		}
		d, ok := productDTO(p)
		if !ok || !p.Active {
			writeError(w, http.StatusBadRequest, "sản phẩm không còn bán")
			return
		}
		if d.Interval != nil {
			mode = "subscription"
		}
		currency, amount, desc, productID = d.Currency, d.Amount, d.Name, &d.ID
		line = &stripe.CheckoutSessionCreateLineItemParams{Price: stripe.String(d.PriceID), Quantity: stripe.Int64(1)}
	} else {
		name := desc
		if name == "" {
			name = "Thanh toán test"
		}
		line = &stripe.CheckoutSessionCreateLineItemParams{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency:    stripe.String("vnd"), // VND là zero-decimal: amount = số đồng
				UnitAmount:  stripe.Int64(amount),
				ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(name)},
			},
		}
	}

	var orderID string
	err := a.db.QueryRow(ctx,
		`INSERT INTO orders (amount, currency, description, customer_id, product_id, mode)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		amount, currency, desc, req.CustomerID, productID, mode).Scan(&orderID)
	if err != nil {
		log.Printf("insert order: %v", err)
		writeError(w, http.StatusInternalServerError, "không lưu được đơn hàng")
		return
	}

	sess, err := a.stripe.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode:                stripe.String(mode),
		Customer:            stripe.String(req.CustomerID),
		ClientReferenceID:   stripe.String(orderID),
		Metadata:            map[string]string{"order_id": orderID},
		AllowPromotionCodes: stripe.Bool(true),
		SuccessURL:          stripe.String(a.frontendURL + "/?order_id=" + orderID),
		CancelURL:           stripe.String(a.frontendURL + "/?order_id=" + orderID + "&canceled=1"),
		LineItems:           []*stripe.CheckoutSessionCreateLineItemParams{line},
	})
	if err != nil {
		// Stripe từ chối (vd. số tiền quá nhỏ, khách không tồn tại): bỏ đơn đi, không để rác trong danh sách.
		_, _ = a.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
		writeStripeError(w, "create session", err)
		return
	}
	if _, err := a.db.Exec(ctx, `UPDATE orders SET stripe_session_id = $1 WHERE id = $2`, sess.ID, orderID); err != nil {
		log.Printf("save session id: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"order_id": orderID, "url": sess.URL})
}
```

- [ ] **Step 2: Thay `backend/webhook.go`**

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

var errBadPayload = errors.New("payload không hợp lệ")

// POST /api/webhook: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (a *App) webhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	event, err := webhook.ConstructEventWithOptions(payload, r.Header.Get("Stripe-Signature"), a.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		log.Printf("webhook signature: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "checkout.session.completed", "checkout.session.async_payment_succeeded",
		"checkout.session.expired", "checkout.session.async_payment_failed":
		err = a.onCheckoutSession(r.Context(), event)
	case "charge.refunded":
		err = a.onChargeRefunded(r.Context(), event)
	}
	switch {
	case errors.Is(err, errBadPayload):
		log.Printf("webhook %s: %v", event.Type, err)
		w.WriteHeader(http.StatusBadRequest)
	case err != nil:
		log.Printf("webhook %s: %v", event.Type, err)
		w.WriteHeader(http.StatusInternalServerError) // Stripe sẽ gửi lại
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (a *App) onCheckoutSession(ctx context.Context, event stripe.Event) error {
	var sess stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
		return fmt.Errorf("%w: %v", errBadPayload, err)
	}
	if event.Type == "checkout.session.expired" || event.Type == "checkout.session.async_payment_failed" {
		_, err := a.db.Exec(ctx, `UPDATE orders SET status = 'expired' WHERE stripe_session_id = $1 AND status = 'pending'`, sess.ID)
		log.Printf("webhook %s → session %s: expired", event.Type, sess.ID)
		return err
	}
	// completed nhưng chưa trả (thanh toán chậm) thì chờ async_payment_succeeded.
	// Mã giảm 100% cho payment_status = no_payment_required: vẫn tính là paid.
	if sess.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid {
		return nil
	}
	var piID, subID *string
	if sess.PaymentIntent != nil && sess.PaymentIntent.ID != "" {
		piID = &sess.PaymentIntent.ID
	}
	if sess.Subscription != nil && sess.Subscription.ID != "" {
		subID = &sess.Subscription.ID
	}
	_, err := a.db.Exec(ctx, `UPDATE orders SET status = 'paid', paid_at = now(),
		payment_intent_id = $2, subscription_id = $3, amount_paid = $4
		WHERE stripe_session_id = $1 AND status IN ('pending', 'expired')`,
		sess.ID, piID, subID, sess.AmountTotal)
	log.Printf("webhook %s → session %s: paid", event.Type, sess.ID)
	return err
}

func (a *App) onChargeRefunded(ctx context.Context, event stripe.Event) error {
	var ch stripe.Charge
	if err := json.Unmarshal(event.Data.Raw, &ch); err != nil {
		return fmt.Errorf("%w: %v", errBadPayload, err)
	}
	if ch.PaymentIntent == nil || ch.PaymentIntent.ID == "" {
		return nil
	}
	_, err := a.db.Exec(ctx, refundSQL, ch.AmountRefunded, ch.PaymentIntent.ID)
	log.Printf("webhook charge.refunded → %s: refunded %d", ch.PaymentIntent.ID, ch.AmountRefunded)
	return err
}
```

- [ ] **Step 3: Build, chạy lại backend và listener với event mới**

Run: `cd backend && go vet ./... && go test ./...` → PASS.
Dừng listener cũ và chạy lại với `--events checkout.session.completed,checkout.session.expired,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,charge.refunded`. Kiểm tra `whsec_` vẫn khớp `.env`.

- [ ] **Step 4: Chạy thử**

```bash
C=<cus_ từ Task 4>; P1=<prod_ áo>; P2=<prod_ gói Pro>
curl -s -XPOST localhost:8080/api/checkout -d "{\"customer_id\":\"$C\",\"amount\":50000}"
curl -s -XPOST localhost:8080/api/checkout -d "{\"customer_id\":\"$C\",\"product_id\":\"$P1\"}"
curl -s -XPOST localhost:8080/api/checkout -d "{\"customer_id\":\"$C\",\"product_id\":\"$P2\"}"
curl -s -XPOST localhost:8080/api/checkout -d '{"amount":50000}'                         # 400 chưa chọn khách
curl -s -XPOST localhost:8080/api/checkout -d "{\"customer_id\":\"cus_khongco\",\"amount\":50000}"  # 502, đơn bị xoá
curl -s "localhost:8080/api/orders?customer_id=$C"
```
Expected: 3 URL `checkout.stripe.com`. Đơn thứ 3 có `"mode":"subscription"`. Danh sách theo khách có đúng 3 đơn `pending`.

---

### Task 6: Chi tiết thanh toán và hoàn tiền

**Files:**
- Modify: `backend/orders.go` (thêm cuối file)
- Modify: `backend/dto_test.go` (thêm test)
- Modify: `backend/main.go` (route)

**Interfaces:**
- Consumes: `orderOr404`, `loadOrder`, `refundSQL` (Task 3); `refundRequest`, `resolveRefund` (Task 2)
- Produces: `type PaymentDetail`, `type RefundDTO`, `func paymentDTO(pi *stripe.PaymentIntent, refunds []*stripe.Refund) PaymentDetail`, handler `getOrderPayment`, `refundOrder`

- [ ] **Step 1: Viết test**

Thêm vào `backend/dto_test.go`:

```go
func TestPaymentDTO(t *testing.T) {
	pi := &stripe.PaymentIntent{Status: "succeeded", LatestCharge: &stripe.Charge{
		AmountRefunded: 10000,
		ReceiptURL:     "https://pay.stripe.com/receipts/x",
		PaymentMethodDetails: &stripe.ChargePaymentMethodDetails{
			Card: &stripe.ChargePaymentMethodDetailsCard{Brand: "visa", Last4: "4242"},
		},
	}}
	refunds := []*stripe.Refund{{ID: "re_1", Amount: 10000, Status: "succeeded", Created: 1_700_000_000}}
	d := paymentDTO(pi, refunds)
	if d.Status != "succeeded" || d.CardBrand == nil || *d.CardBrand != "visa" || *d.CardLast4 != "4242" ||
		d.ReceiptURL == nil || d.AmountRefunded != 10000 || d.FailureMessage != nil {
		t.Fatalf("got %+v", d)
	}
	if len(d.Refunds) != 1 || d.Refunds[0].ID != "re_1" || d.Refunds[0].Created.Unix() != 1_700_000_000 {
		t.Fatalf("refunds: %+v", d.Refunds)
	}

	failed := paymentDTO(&stripe.PaymentIntent{Status: "requires_payment_method",
		LastPaymentError: &stripe.Error{Msg: "Your card was declined."}}, nil)
	if failed.FailureMessage == nil || *failed.FailureMessage != "Your card was declined." || failed.CardBrand != nil {
		t.Fatalf("failed: %+v", failed)
	}
	if failed.Refunds == nil {
		t.Fatal("refunds must be [] not null")
	}
}
```

- [ ] **Step 2: Chạy test để thấy lỗi**

Run: `cd backend && go test ./...`
Expected: FAIL `undefined: paymentDTO`.

- [ ] **Step 3: Thêm vào `backend/orders.go`**

Thêm import `"time"` và `"github.com/stripe/stripe-go/v87"`, rồi:

```go
type RefundDTO struct {
	ID      string    `json:"id"`
	Amount  int64     `json:"amount"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}

type PaymentDetail struct {
	Status         string      `json:"status"`
	CardBrand      *string     `json:"card_brand"`
	CardLast4      *string     `json:"card_last4"`
	ReceiptURL     *string     `json:"receipt_url"`
	FailureMessage *string     `json:"failure_message"`
	AmountRefunded int64       `json:"amount_refunded"`
	Refunds        []RefundDTO `json:"refunds"`
}

func paymentDTO(pi *stripe.PaymentIntent, refunds []*stripe.Refund) PaymentDetail {
	d := PaymentDetail{Status: string(pi.Status), Refunds: []RefundDTO{}}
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
		d.Refunds = append(d.Refunds, RefundDTO{ID: rf.ID, Amount: rf.Amount, Status: string(rf.Status), Created: unixTime(rf.Created)})
	}
	return d
}

// GET /api/orders/{id}/payment
func (a *App) getOrderPayment(w http.ResponseWriter, r *http.Request) {
	o, ok := a.orderOr404(w, r)
	if !ok {
		return
	}
	if o.Mode != "payment" || o.PaymentIntentID == nil {
		writeError(w, http.StatusNotFound, "đơn này chưa có thanh toán một lần trên Stripe")
		return
	}
	ctx := r.Context()
	pi, err := a.stripe.V1PaymentIntents.Retrieve(ctx, *o.PaymentIntentID, &stripe.PaymentIntentRetrieveParams{
		Expand: []*string{stripe.String("latest_charge")},
	})
	if err != nil {
		writeStripeError(w, "get payment intent", err)
		return
	}
	var refunds []*stripe.Refund
	for rf, err := range a.stripe.V1Refunds.List(ctx, &stripe.RefundListParams{ListParams: listLimit(20), PaymentIntent: o.PaymentIntentID}).All(ctx) {
		if err != nil {
			writeStripeError(w, "list refunds", err)
			return
		}
		refunds = append(refunds, rf)
	}
	writeJSON(w, http.StatusOK, paymentDTO(pi, refunds))
}

// POST /api/orders/{id}/refund
func (a *App) refundOrder(w http.ResponseWriter, r *http.Request) {
	var req refundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	o, ok := a.orderOr404(w, r)
	if !ok {
		return
	}
	if o.Mode != "payment" || o.Status != "paid" || o.PaymentIntentID == nil {
		writeError(w, http.StatusBadRequest, "chỉ hoàn tiền được cho đơn thanh toán một lần đã trả")
		return
	}
	paid := o.Amount
	if o.AmountPaid != nil {
		paid = *o.AmountPaid
	}
	amount, err := resolveRefund(req.Amount, paid, o.RefundedAmount)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()
	if _, err := a.stripe.V1Refunds.Create(ctx, &stripe.RefundCreateParams{
		PaymentIntent: o.PaymentIntentID,
		Amount:        stripe.Int64(amount),
	}); err != nil {
		writeStripeError(w, "create refund", err)
		return
	}
	if _, err := a.db.Exec(ctx, refundSQL, o.RefundedAmount+amount, *o.PaymentIntentID); err != nil {
		log.Printf("save refund: %v", err) // webhook charge.refunded sẽ cập nhật lại
	}
	if o, err = a.loadOrder(ctx, o.ID); err != nil {
		log.Printf("reload order: %v", err)
		writeError(w, http.StatusInternalServerError, "đã hoàn tiền nhưng không đọc lại được đơn")
		return
	}
	writeJSON(w, http.StatusOK, o)
}
```

- [ ] **Step 4: Route trong `backend/main.go`**

```go
	mux.HandleFunc("GET /api/orders/{id}/payment", app.getOrderPayment)
	mux.HandleFunc("POST /api/orders/{id}/refund", app.refundOrder)
```

- [ ] **Step 5: Test**

Run: `cd backend && go vet ./... && go test ./...` → PASS.
Chạy thử: `curl -s localhost:8080/api/orders/<id đơn pending>/payment` → 404. `curl -s -XPOST localhost:8080/api/orders/<id đơn pending>/refund -d '{}'` → 400. Đơn đã trả được kiểm tra ở Task 10.

---

### Task 7: Subscription, Billing Portal, mã giảm giá, số dư

**Files:**
- Create: `backend/subscriptions.go`, `backend/coupons.go`, `backend/balance.go`
- Modify: `backend/dto_test.go`, `backend/main.go`

**Interfaces:**
- Consumes: `productNames` (Task 4), `couponRequest`, `portalRequest`, `isID` (Task 2)
- Produces: `type Subscription`, `func subscriptionDTO(s *stripe.Subscription, names map[string]string) Subscription`, `type Coupon`, `func couponDTO(pc *stripe.PromotionCode) Coupon`, `type BalanceOut`, handler `listSubscriptions, cancelSubscription, createBillingPortal, listCoupons, createCoupon, getBalance`

- [ ] **Step 1: Viết test**

Thêm vào `backend/dto_test.go`:

```go
func TestSubscriptionDTO(t *testing.T) {
	s := &stripe.Subscription{ID: "sub_1", Status: "active", CancelAtPeriodEnd: true, Items: &stripe.SubscriptionItemList{
		Data: []*stripe.SubscriptionItem{{CurrentPeriodEnd: 1_800_000_000, Price: &stripe.Price{
			UnitAmount: 99000, Currency: "vnd", Recurring: &stripe.PriceRecurring{Interval: "month"},
			Product: &stripe.Product{ID: "prod_2"}}}},
	}}
	d := subscriptionDTO(s, map[string]string{"prod_2": "Gói Pro"})
	if d.ID != "sub_1" || d.Status != "active" || !d.CancelAtPeriodEnd || d.ProductName != "Gói Pro" ||
		d.Amount != 99000 || d.Currency != "vnd" || d.Interval != "month" ||
		d.CurrentPeriodEnd == nil || d.CurrentPeriodEnd.Unix() != 1_800_000_000 {
		t.Fatalf("got %+v", d)
	}
	empty := subscriptionDTO(&stripe.Subscription{ID: "sub_2", Status: "canceled"}, nil)
	if empty.CurrentPeriodEnd != nil || empty.ProductName != "" {
		t.Fatalf("empty: %+v", empty)
	}
}

func TestCouponDTO(t *testing.T) {
	pct := couponDTO(&stripe.PromotionCode{ID: "promo_1", Code: "GIAM10", Promotion: &stripe.PromotionCodePromotion{
		Coupon: &stripe.Coupon{PercentOff: 10, Duration: "repeating", DurationInMonths: 3}}})
	if pct.Code != "GIAM10" || pct.PercentOff == nil || *pct.PercentOff != 10 || pct.AmountOff != nil ||
		pct.Duration != "repeating" || pct.DurationInMonths == nil || *pct.DurationInMonths != 3 {
		t.Fatalf("percent: %+v", pct)
	}
	amt := couponDTO(&stripe.PromotionCode{ID: "promo_2", Code: "BOT20K", Promotion: &stripe.PromotionCodePromotion{
		Coupon: &stripe.Coupon{AmountOff: 20000, Currency: "vnd", Duration: "once"}}})
	if amt.AmountOff == nil || *amt.AmountOff != 20000 || amt.Currency == nil || *amt.Currency != "vnd" ||
		amt.PercentOff != nil || amt.DurationInMonths != nil {
		t.Fatalf("amount: %+v", amt)
	}
}
```

- [ ] **Step 2: Chạy test để thấy lỗi**

Run: `cd backend && go test ./...`
Expected: FAIL `undefined: subscriptionDTO`, `undefined: couponDTO`.

- [ ] **Step 3: Tạo `backend/subscriptions.go`**

```go
package main

import (
	"context"
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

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

// Ở API version mới, current_period_end nằm ở subscription item.
func subscriptionDTO(s *stripe.Subscription, names map[string]string) Subscription {
	d := Subscription{ID: s.ID, Status: string(s.Status), CancelAtPeriodEnd: s.CancelAtPeriodEnd}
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

func (a *App) subscriptionsOut(ctx context.Context, subs []*stripe.Subscription) ([]Subscription, error) {
	names, err := a.productNames(ctx, subProductIDs(subs))
	if err != nil {
		return nil, err
	}
	out := []Subscription{}
	for _, s := range subs {
		out = append(out, subscriptionDTO(s, names))
	}
	return out, nil
}

// GET /api/subscriptions?customer_id=
func (a *App) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	customer := r.URL.Query().Get("customer_id")
	if !isID(customer, "cus_") {
		writeError(w, http.StatusBadRequest, "chưa chọn khách hàng")
		return
	}
	ctx := r.Context()
	params := &stripe.SubscriptionListParams{ListParams: listLimit(20), Customer: stripe.String(customer), Status: stripe.String("all")}
	var subs []*stripe.Subscription
	for s, err := range a.stripe.V1Subscriptions.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list subscriptions", err)
			return
		}
		subs = append(subs, s)
	}
	out, err := a.subscriptionsOut(ctx, subs)
	if err != nil {
		writeStripeError(w, "product names", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/subscriptions/{id}/cancel: huỷ ở cuối kỳ.
func (a *App) cancelSubscription(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isID(id, "sub_") {
		writeError(w, http.StatusBadRequest, "subscription id không hợp lệ")
		return
	}
	ctx := r.Context()
	s, err := a.stripe.V1Subscriptions.Update(ctx, id, &stripe.SubscriptionUpdateParams{CancelAtPeriodEnd: stripe.Bool(true)})
	if err != nil {
		writeStripeError(w, "cancel subscription", err)
		return
	}
	out, err := a.subscriptionsOut(ctx, []*stripe.Subscription{s})
	if err != nil {
		writeStripeError(w, "product names", err)
		return
	}
	writeJSON(w, http.StatusOK, out[0])
}

// POST /api/billing-portal
func (a *App) createBillingPortal(w http.ResponseWriter, r *http.Request) {
	var req portalRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !isID(req.CustomerID, "cus_") {
		writeError(w, http.StatusBadRequest, "chưa chọn khách hàng")
		return
	}
	sess, err := a.stripe.V1BillingPortalSessions.Create(r.Context(), &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(req.CustomerID),
		ReturnURL: stripe.String(a.frontendURL + "/#subscriptions"),
	})
	if err != nil {
		writeStripeError(w, "billing portal", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": sess.URL})
}
```

- [ ] **Step 4: Tạo `backend/coupons.go`**

```go
package main

import (
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

type Coupon struct {
	ID               string   `json:"id"`
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Currency         *string  `json:"currency"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func couponDTO(pc *stripe.PromotionCode) Coupon {
	d := Coupon{ID: pc.ID, Code: pc.Code}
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

// GET /api/coupons
func (a *App) listCoupons(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := &stripe.PromotionCodeListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.promotion.coupon")},
	}
	out := []Coupon{}
	for pc, err := range a.stripe.V1PromotionCodes.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list promotion codes", err)
			return
		}
		out = append(out, couponDTO(pc))
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/coupons: tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (a *App) createCoupon(w http.ResponseWriter, r *http.Request) {
	var req couponRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()
	cp := &stripe.CouponCreateParams{
		Name:             stripe.String(req.Code),
		Duration:         stripe.String(req.Duration),
		DurationInMonths: req.DurationInMonths,
		PercentOff:       req.PercentOff,
	}
	if req.AmountOff != nil {
		cp.AmountOff, cp.Currency = req.AmountOff, stripe.String("vnd")
	}
	coupon, err := a.stripe.V1Coupons.Create(ctx, cp)
	if err != nil {
		writeStripeError(w, "create coupon", err)
		return
	}
	pc, err := a.stripe.V1PromotionCodes.Create(ctx, &stripe.PromotionCodeCreateParams{
		Code:      stripe.String(req.Code),
		Promotion: &stripe.PromotionCodeCreatePromotionParams{Type: stripe.String("coupon"), Coupon: stripe.String(coupon.ID)},
		Expand:    []*string{stripe.String("promotion.coupon")},
	})
	if err != nil {
		// Mã trùng chẳng hạn: xoá coupon vừa tạo để không để rác.
		if _, derr := a.stripe.V1Coupons.Delete(ctx, coupon.ID, nil); derr != nil {
			log.Printf("delete orphan coupon %s: %v", coupon.ID, derr)
		}
		writeStripeError(w, "create promotion code", err)
		return
	}
	writeJSON(w, http.StatusCreated, couponDTO(pc))
}
```

- [ ] **Step 5: Tạo `backend/balance.go`**

```go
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
```

- [ ] **Step 6: Route trong `backend/main.go`**

```go
	mux.HandleFunc("GET /api/subscriptions", app.listSubscriptions)
	mux.HandleFunc("POST /api/subscriptions/{id}/cancel", app.cancelSubscription)
	mux.HandleFunc("POST /api/billing-portal", app.createBillingPortal)
	mux.HandleFunc("GET /api/coupons", app.listCoupons)
	mux.HandleFunc("POST /api/coupons", app.createCoupon)
	mux.HandleFunc("GET /api/balance", app.getBalance)
```

- [ ] **Step 7: Test và chạy thử**

Run: `cd backend && go vet ./... && go test ./...` → PASS. Khởi động lại backend, rồi:

```bash
curl -s -XPOST localhost:8080/api/coupons -d '{"code":"giam10","percent_off":10,"duration":"once"}'
curl -s -XPOST localhost:8080/api/coupons -d '{"code":"GIAM10","percent_off":10,"duration":"once"}'   # 502 mã trùng
curl -s -XPOST localhost:8080/api/coupons -d '{"code":"BOT20K","amount_off":20000,"duration":"forever"}'
curl -s localhost:8080/api/coupons
curl -s "localhost:8080/api/subscriptions?customer_id=$C"     # [] trước khi đăng ký
curl -s localhost:8080/api/subscriptions                       # 400
curl -s -XPOST localhost:8080/api/billing-portal -d "{\"customer_id\":\"$C\"}"
curl -s localhost:8080/api/balance | head -c 600
```
Expected: mã `GIAM10` và `BOT20K` có trong danh sách. Billing portal trả `url`, hoặc trả 502 kèm thông báo cần cấu hình portal. Số dư có `available`, `pending` và `transactions`.

---

### Task 8: Frontend: khung trang, chọn khách, mua hàng, đơn hàng

**Files:**
- Modify: `frontend/src/api/client.ts`, `frontend/src/App.tsx` (thay toàn bộ), `frontend/src/index.css` (thêm cuối)
- Create: `frontend/src/format.ts`, `frontend/src/components/CustomerPicker.tsx`, `ShopTab.tsx`, `Result.tsx`, `OrdersTab.tsx`
- Create tạm: `frontend/src/components/SubscriptionsTab.tsx`, `ProductsTab.tsx`, `CouponsTab.tsx`, `BalanceTab.tsx`. Mỗi file chỉ export một component trả `<p className="hint">Đang làm…</p>`. Task 9 sẽ thay.

**Interfaces:**
- Consumes: kiểu từ `spec.yml` (Task 1), tất cả endpoint backend
- Produces: `money(amount, currency)`, `dateTime(iso)`, `date(iso)`, `INTERVAL_LABEL` trong `format.ts`; `errorText(error)` và các kiểu trong `api/client.ts`; mỗi tab là `export function XTab({ customerId }: { customerId: string })` (Products, Coupons, Balance không nhận prop)

- [ ] **Step 1: `frontend/src/api/client.ts`**

```ts
import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

// Kiểu dữ liệu sinh từ ../spec.yml (npm run gen:api). Đổi API thì sửa spec.yml trước.
export const api = createClient<paths>({ baseUrl: '' })

type S = components['schemas']
export type Order = S['Order']
export type Customer = S['Customer']
export type Product = S['Product']
export type PaymentDetail = S['PaymentDetail']
export type Subscription = S['Subscription']
export type Coupon = S['Coupon']
export type Balance = S['Balance']
export type CheckoutRequest = S['CheckoutRequest']

export function errorText(error: unknown): string {
  if (error && typeof error === 'object' && 'error' in error && typeof error.error === 'string') return error.error
  return 'Không gọi được backend (đã chạy backend chưa?)'
}
```

- [ ] **Step 2: `frontend/src/format.ts`**

```ts
// Stripe tính tiền theo đơn vị nhỏ nhất; các tiền tệ này không có số lẻ (VND: amount = số đồng).
const ZERO_DECIMAL = new Set(['bif', 'clp', 'djf', 'gnf', 'jpy', 'kmf', 'krw', 'mga', 'pyg', 'rwf', 'ugx', 'vnd', 'vuv', 'xaf', 'xof', 'xpf'])

export function money(amount: number, currency = 'vnd'): string {
  const c = currency.toLowerCase()
  const value = ZERO_DECIMAL.has(c) ? amount : amount / 100
  return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: c.toUpperCase() }).format(value)
}

export const dateTime = (iso: string) => new Date(iso).toLocaleString('vi-VN')
export const date = (iso: string) => new Date(iso).toLocaleDateString('vi-VN')

export const INTERVAL_LABEL: Record<string, string> = { day: 'ngày', week: 'tuần', month: 'tháng', year: 'năm' }

// Ô nhập tiền VND: giữ chữ số, tối đa 8 chữ số.
export const parseVnd = (s: string) => Number(s.replace(/\D/g, '').slice(0, 8)) || 0
export const showVnd = (n: number) => (n ? n.toLocaleString('vi-VN') : '')
```

- [ ] **Step 3: `frontend/src/App.tsx`**

```tsx
import { useEffect, useState } from 'react'
import { BalanceTab } from './components/BalanceTab'
import { CouponsTab } from './components/CouponsTab'
import { CustomerPicker } from './components/CustomerPicker'
import { OrdersTab } from './components/OrdersTab'
import { ProductsTab } from './components/ProductsTab'
import { Result } from './components/Result'
import { ShopTab } from './components/ShopTab'
import { SubscriptionsTab } from './components/SubscriptionsTab'

const TABS = [
  ['shop', 'Mua hàng'],
  ['orders', 'Đơn hàng'],
  ['subscriptions', 'Subscription'],
  ['products', 'Sản phẩm'],
  ['coupons', 'Mã giảm giá'],
  ['balance', 'Số dư'],
] as const
type Tab = (typeof TABS)[number][0]

function tabFromHash(): Tab {
  const h = window.location.hash.slice(1)
  return TABS.find(([k]) => k === h)?.[0] ?? 'shop'
}

export default function App() {
  const [tab, setTab] = useState<Tab>(tabFromHash)
  const [customerId, setCustomerId] = useState(() => localStorage.getItem('customer_id') ?? '')

  useEffect(() => {
    const onHash = () => setTab(tabFromHash())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  function pickCustomer(id: string) {
    setCustomerId(id)
    if (id) localStorage.setItem('customer_id', id)
    else localStorage.removeItem('customer_id')
  }

  const params = new URLSearchParams(window.location.search)
  const returnedOrderId = params.get('order_id')

  return (
    <main>
      <header className="top">
        <h1>Test thanh toán Stripe</h1>
        <CustomerPicker value={customerId} onChange={pickCustomer} />
      </header>
      {returnedOrderId && <Result orderId={returnedOrderId} canceled={params.has('canceled')} />}
      <nav className="tabs">
        {TABS.map(([key, label]) => (
          <a key={key} href={`#${key}`} className={key === tab ? 'tab on' : 'tab'}>
            {label}
          </a>
        ))}
      </nav>
      {tab === 'shop' && <ShopTab customerId={customerId} />}
      {tab === 'orders' && <OrdersTab key={customerId} customerId={customerId} />}
      {tab === 'subscriptions' && <SubscriptionsTab key={customerId} customerId={customerId} />}
      {tab === 'products' && <ProductsTab />}
      {tab === 'coupons' && <CouponsTab />}
      {tab === 'balance' && <BalanceTab />}
    </main>
  )
}
```

- [ ] **Step 4: `frontend/src/components/CustomerPicker.tsx`**

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Customer } from '../api/client'

export function CustomerPicker({ value, onChange }: { value: string; onChange: (id: string) => void }) {
  const [customers, setCustomers] = useState<Customer[]>([])
  const [adding, setAdding] = useState(false)
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/customers').then(({ data, error }) => (data ? setCustomers(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/customers', { body: { name: name.trim() || undefined, email: email.trim() } })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setCustomers((list) => [data, ...list])
    onChange(data.id)
    setAdding(false)
    setName('')
    setEmail('')
  }

  return (
    <div className="customer">
      {adding ? (
        <form className="row" onSubmit={create}>
          <input placeholder="Tên" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} />
          <input placeholder="Email" type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoFocus />
          <button className="chip" disabled={busy}>Tạo</button>
          <button type="button" className="chip" onClick={() => setAdding(false)}>Huỷ</button>
        </form>
      ) : (
        <div className="row">
          <select value={value} onChange={(e) => onChange(e.target.value)} aria-label="Khách hàng">
            <option value="">Chọn khách hàng…</option>
            {value && !customers.some((c) => c.id === value) && <option value={value}>{value}</option>}
            {customers.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name ? `${c.name} · ${c.email}` : c.email || c.id}
              </option>
            ))}
          </select>
          <button className="chip" onClick={() => setAdding(true)}>+ Khách mới</button>
        </div>
      )}
      {error && <p className="error">{error}</p>}
    </div>
  )
}
```

- [ ] **Step 5: `frontend/src/components/ShopTab.tsx`**

```tsx
import { useEffect, useState } from 'react'
import { api, errorText, type CheckoutRequest, type Product } from '../api/client'
import { INTERVAL_LABEL, money, parseVnd, showVnd } from '../format'

const PRESETS = [10_000, 50_000, 200_000, 1_000_000]

export function ShopTab({ customerId }: { customerId: string }) {
  const [products, setProducts] = useState<Product[] | null>(null)
  const [buying, setBuying] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/products').then(({ data, error }) => (data ? setProducts(data) : setError(errorText(error))))
  }, [])

  async function buy(body: CheckoutRequest, key: string) {
    setBuying(key)
    setError('')
    const { data, error } = await api.POST('/api/checkout', { body })
    if (data) {
      window.location.href = data.url // sang trang thanh toán của Stripe
      return
    }
    setError(errorText(error))
    setBuying('')
  }

  const disabled = !customerId || !!buying
  return (
    <>
      {!customerId && <p className="notice">Chọn hoặc tạo khách hàng ở trên trước khi mua.</p>}
      {error && <p className="error">{error}</p>}
      <section className="grid">
        {products?.length === 0 && (
          <p className="hint">
            Chưa có sản phẩm. Tạo ở tab <a href="#products">Sản phẩm</a>.
          </p>
        )}
        {products?.map((p) => (
          <div key={p.id} className="card product">
            <h3>{p.name}</h3>
            {p.description && <p className="hint">{p.description}</p>}
            <p className="price">
              {money(p.amount, p.currency)}
              {p.interval && <span> / {INTERVAL_LABEL[p.interval]}</span>}
            </p>
            <button className="buy" disabled={disabled} onClick={() => buy({ customer_id: customerId, product_id: p.id }, p.id)}>
              {buying === p.id ? 'Đang chuyển…' : p.interval ? 'Đăng ký' : 'Mua ngay'}
            </button>
          </div>
        ))}
      </section>
      <CustomAmount
        disabled={disabled}
        loading={buying === 'custom'}
        onBuy={(amount, description) => buy({ customer_id: customerId, amount, description }, 'custom')}
      />
      <p className="hint">
        Thẻ test: <code>4242 4242 4242 4242</code>, ngày hết hạn bất kỳ trong tương lai, CVC bất kỳ. Thẻ bị từ chối:{' '}
        <code>4000 0000 0000 0002</code>. Mã giảm giá nhập trên trang Stripe.
      </p>
    </>
  )
}

function CustomAmount({ disabled, loading, onBuy }: { disabled: boolean; loading: boolean; onBuy: (amount: number, description?: string) => void }) {
  const [amount, setAmount] = useState(50_000)
  const [description, setDescription] = useState('')
  return (
    <section className="card">
      <h2>Số tiền tự nhập</h2>
      <label>
        Số tiền (VND)
        <input inputMode="numeric" value={showVnd(amount)} onChange={(e) => setAmount(parseVnd(e.target.value))} placeholder="Nhập số tiền" />
      </label>
      <div className="presets">
        {PRESETS.map((p) => (
          <button key={p} type="button" className={p === amount ? 'chip on' : 'chip'} onClick={() => setAmount(p)}>
            {money(p)}
          </button>
        ))}
      </div>
      <label>
        Mô tả (không bắt buộc)
        <input value={description} maxLength={200} onChange={(e) => setDescription(e.target.value)} placeholder="Thanh toán test" />
      </label>
      <button className="buy" disabled={disabled || amount < 1} onClick={() => onBuy(amount, description.trim() || undefined)}>
        {loading ? 'Đang chuyển sang Stripe…' : `Mua ngay · ${money(amount)}`}
      </button>
    </section>
  )
}
```

- [ ] **Step 6: `frontend/src/components/Result.tsx`**

```tsx
import { useEffect, useState } from 'react'
import { api, type Order } from '../api/client'
import { money } from '../format'

// Trang Stripe quay về. Trạng thái do webhook cập nhật nên hỏi lại vài lần cho tới khi hết "pending".
export function Result({ orderId, canceled }: { orderId: string; canceled: boolean }) {
  const [order, setOrder] = useState<Order | null>(null)
  const [notFound, setNotFound] = useState(false)
  const [gaveUp, setGaveUp] = useState(false)

  useEffect(() => {
    let tries = 0
    let timer: number | undefined
    let stopped = false
    async function poll() {
      const { data, response } = await api.GET('/api/orders/{id}', { params: { path: { id: orderId } } })
      if (stopped) return
      if (response.status === 404) return setNotFound(true)
      if (data) setOrder(data)
      const pending = !data || data.status === 'pending'
      if (pending && !canceled && ++tries < 15) timer = window.setTimeout(poll, 2000)
      else if (pending && !canceled) setGaveUp(true)
    }
    void poll()
    return () => {
      stopped = true
      window.clearTimeout(timer)
    }
  }, [orderId, canceled])

  let title = 'Đang xác nhận thanh toán…'
  let tone = 'pending'
  if (notFound) [title, tone] = ['Không tìm thấy đơn hàng', 'expired']
  else if (order?.status === 'paid' || order?.status === 'refunded')
    [title, tone] = [order.mode === 'subscription' ? 'Đăng ký gói thành công' : 'Thanh toán thành công', 'paid']
  else if (order?.status === 'expired') [title, tone] = ['Phiên thanh toán đã hết hạn', 'expired']
  else if (canceled) [title, tone] = ['Bạn đã huỷ thanh toán', 'expired']
  else if (gaveUp) title = 'Chưa nhận được webhook. Kiểm tra cửa sổ stripe listen.'

  const paid = order?.amount_paid ?? order?.amount
  return (
    <section className={`card result ${tone}`}>
      <h2>{title}</h2>
      {order && paid !== undefined && (
        <p>
          {money(paid, order.currency)}
          {order.amount_paid !== null && order.amount_paid < order.amount && <> (giá gốc {money(order.amount, order.currency)})</>} ·{' '}
          {order.description || 'Thanh toán test'}
        </p>
      )}
      <a className="chip" href="/#orders">Đóng</a>
    </section>
  )
}
```

- [ ] **Step 7: `frontend/src/components/OrdersTab.tsx`**

```tsx
import { Fragment, useCallback, useEffect, useState } from 'react'
import { api, errorText, type Order, type PaymentDetail } from '../api/client'
import { dateTime, money, parseVnd, showVnd } from '../format'

export const STATUS_LABEL: Record<Order['status'], string> = {
  pending: 'Đang chờ',
  paid: 'Đã thanh toán',
  expired: 'Hết hạn',
  refunded: 'Đã hoàn tiền',
}

const paidOf = (o: Order) => o.amount_paid ?? o.amount

export function OrdersTab({ customerId }: { customerId: string }) {
  const [all, setAll] = useState(!customerId)
  const [orders, setOrders] = useState<Order[]>([])
  const [open, setOpen] = useState<string | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    const query = all || !customerId ? {} : { customer_id: customerId }
    const { data, error } = await api.GET('/api/orders', { params: { query } })
    if (data) setOrders(data)
    else setError(errorText(error))
  }, [all, customerId])

  useEffect(() => {
    void load()
  }, [load])

  return (
    <section className="orders">
      <div className="orders-head">
        <label className="inline">
          <input type="checkbox" checked={all || !customerId} disabled={!customerId} onChange={(e) => setAll(e.target.checked)} />
          Mọi khách hàng
        </label>
        <button className="chip" onClick={() => void load()}>Làm mới</button>
      </div>
      {error && <p className="error">{error}</p>}
      {orders.length === 0 ? (
        <p className="hint">Chưa có đơn nào.</p>
      ) : (
        <table>
          <tbody>
            {orders.map((o) => (
              <Fragment key={o.id}>
                <tr className="clickable" onClick={() => setOpen(open === o.id ? null : o.id)}>
                  <td>{dateTime(o.created_at)}</td>
                  <td>
                    {o.description || 'Thanh toán test'}
                    {o.mode === 'subscription' && <span className="tag">Gói</span>}
                  </td>
                  <td className="num">{money(paidOf(o), o.currency)}</td>
                  <td>
                    <span className={`badge ${o.status}`}>{STATUS_LABEL[o.status]}</span>
                    {o.status === 'paid' && o.refunded_amount > 0 && (
                      <div className="hint">Hoàn 1 phần: {money(o.refunded_amount, o.currency)}</div>
                    )}
                  </td>
                </tr>
                {open === o.id && (
                  <tr>
                    <td colSpan={4} className="detail">
                      <OrderDetail order={o} onChanged={load} />
                    </td>
                  </tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

function OrderDetail({ order, onChanged }: { order: Order; onChanged: () => Promise<void> }) {
  if (order.mode === 'subscription')
    return (
      <p className="hint">
        Đơn đăng ký gói ({order.subscription_id ?? 'chưa có subscription'}). Quản lý ở tab <a href="#subscriptions">Subscription</a>.
      </p>
    )
  if (!order.payment_intent_id) return <p className="hint">Chưa có thanh toán trên Stripe.</p>
  return <PaymentPanel order={order} onChanged={onChanged} />
}

function PaymentPanel({ order, onChanged }: { order: Order; onChanged: () => Promise<void> }) {
  const [detail, setDetail] = useState<PaymentDetail | null>(null)
  const [amount, setAmount] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const loadDetail = useCallback(async () => {
    const { data, error } = await api.GET('/api/orders/{id}/payment', { params: { path: { id: order.id } } })
    if (data) setDetail(data)
    else setError(errorText(error))
  }, [order.id])

  useEffect(() => {
    void loadDetail()
  }, [loadDetail])

  const remaining = paidOf(order) - order.refunded_amount

  async function refund() {
    if (!window.confirm(`Hoàn ${money(amount || remaining, order.currency)}?`)) return
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/orders/{id}/refund', {
      params: { path: { id: order.id } },
      body: amount ? { amount } : {},
    })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setAmount(0)
    await Promise.all([onChanged(), loadDetail()])
  }

  return (
    <div className="panel">
      {detail && (
        <dl>
          <dt>Trạng thái Stripe</dt>
          <dd>{detail.status}</dd>
          {detail.card_brand && (
            <>
              <dt>Thẻ</dt>
              <dd>
                {detail.card_brand.toUpperCase()} •••• {detail.card_last4}
              </dd>
            </>
          )}
          {detail.failure_message && (
            <>
              <dt>Lý do lỗi</dt>
              <dd>{detail.failure_message}</dd>
            </>
          )}
          {detail.receipt_url && (
            <>
              <dt>Biên lai</dt>
              <dd>
                <a href={detail.receipt_url} target="_blank" rel="noreferrer">Mở biên lai</a>
              </dd>
            </>
          )}
          {detail.refunds.map((r) => (
            <Fragment key={r.id}>
              <dt>Hoàn tiền</dt>
              <dd>
                {money(r.amount, order.currency)} · {r.status} · {dateTime(r.created)}
              </dd>
            </Fragment>
          ))}
        </dl>
      )}
      {order.status === 'paid' && remaining > 0 && (
        <div className="row">
          <input
            inputMode="numeric"
            value={showVnd(amount)}
            onChange={(e) => setAmount(Math.min(parseVnd(e.target.value), remaining))}
            placeholder={`Để trống: hoàn ${money(remaining, order.currency)}`}
          />
          <button className="chip danger" disabled={busy} onClick={refund}>
            {busy ? 'Đang hoàn…' : 'Hoàn tiền'}
          </button>
        </div>
      )}
      {error && <p className="error">{error}</p>}
    </div>
  )
}
```

- [ ] **Step 8: Thêm vào cuối `frontend/src/index.css`**

```css
main { max-width: 760px; }
h3 { font-size: 16px; margin: 0; }

.top { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 16px; }
.top h1 { margin: 0; }
.row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.row input { flex: 1; min-width: 140px; }

select {
  font: inherit;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--card);
  max-width: 320px;
}

.tabs { display: flex; gap: 4px; border-bottom: 1px solid var(--border); margin: 16px 0; overflow-x: auto; }
.tab { padding: 8px 12px; color: var(--muted); text-decoration: none; border-bottom: 2px solid transparent; white-space: nowrap; }
.tab.on { color: var(--accent); border-bottom-color: var(--accent); font-weight: 600; }

.notice { background: var(--amber-bg); color: var(--amber); padding: 10px 12px; border-radius: 8px; margin: 0 0 16px; }
.grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 12px; margin-bottom: 16px; }
.product { gap: 8px; padding: 16px; }
.price { font-size: 20px; font-weight: 600; margin: 0; }
.price span { font-size: 14px; font-weight: 400; color: var(--muted); }
section.card + .hint { margin-top: 16px; }

.result { margin-bottom: 8px; }
.result .chip { justify-self: start; text-decoration: none; color: inherit; }

label.inline { display: flex; gap: 6px; align-items: center; font-weight: 400; }
tr.clickable { cursor: pointer; }
tr.clickable:hover { background: var(--bg); }
td.detail { background: var(--bg); }
.panel { display: grid; gap: 12px; }
dl { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px; margin: 0; }
dt { color: var(--muted); }
dd { margin: 0; }
.tag { font-size: 11px; margin-left: 6px; padding: 1px 6px; border-radius: 4px; background: var(--bg); border: 1px solid var(--border); }
.chip.danger { border-color: var(--red); color: var(--red); }
.chip:disabled { opacity: 0.5; cursor: not-allowed; }
.badge.refunded { color: var(--muted); background: var(--bg); border: 1px solid var(--border); }
```

- [ ] **Step 9: File tạm cho 4 tab còn lại**

`frontend/src/components/SubscriptionsTab.tsx`:

```tsx
export function SubscriptionsTab(_: { customerId: string }) {
  return <p className="hint">Đang làm…</p>
}
```

`ProductsTab.tsx`, `CouponsTab.tsx`, `BalanceTab.tsx` (đổi tên hàm theo file):

```tsx
export function ProductsTab() {
  return <p className="hint">Đang làm…</p>
}
```

- [ ] **Step 10: Build và lint**

Run: `cd frontend && npm run build && npm run lint`
Expected: PASS. Mở http://localhost:5173: tạo khách, thấy sản phẩm từ Task 4, bấm Mua ngay được chuyển sang Stripe. Tab Đơn hàng lọc theo khách.

---

### Task 9: Frontend: subscription, sản phẩm, mã giảm giá, số dư

**Files:**
- Modify (thay toàn bộ): `frontend/src/components/SubscriptionsTab.tsx`, `ProductsTab.tsx`, `CouponsTab.tsx`, `BalanceTab.tsx`
- Modify: `frontend/src/index.css` (thêm cuối)

**Interfaces:**
- Consumes: `api`, `errorText`, kiểu `Subscription | Product | Coupon | Balance` (Task 8); `money`, `date`, `dateTime`, `INTERVAL_LABEL`, `parseVnd`, `showVnd` (Task 8)

- [ ] **Step 1: `SubscriptionsTab.tsx`**

```tsx
import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Subscription } from '../api/client'
import { date, INTERVAL_LABEL, money } from '../format'

const SUB_STATUS: Record<string, string> = {
  active: 'Đang hoạt động',
  trialing: 'Dùng thử',
  past_due: 'Quá hạn',
  unpaid: 'Chưa trả',
  canceled: 'Đã huỷ',
  incomplete: 'Chưa hoàn tất',
  incomplete_expired: 'Hết hạn',
  paused: 'Tạm dừng',
}

export function SubscriptionsTab({ customerId }: { customerId: string }) {
  const [subs, setSubs] = useState<Subscription[] | null>(null)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    if (!customerId) return
    const { data, error } = await api.GET('/api/subscriptions', { params: { query: { customer_id: customerId } } })
    if (data) setSubs(data)
    else setError(errorText(error))
  }, [customerId])

  useEffect(() => {
    void load()
  }, [load])

  if (!customerId) return <p className="notice">Chọn khách hàng ở trên để xem subscription.</p>

  async function cancel(s: Subscription) {
    if (!window.confirm(`Huỷ gói "${s.product_name}" vào cuối kỳ?`)) return
    setBusy(s.id)
    setError('')
    const { error } = await api.POST('/api/subscriptions/{id}/cancel', { params: { path: { id: s.id } } })
    setBusy('')
    if (error) setError(errorText(error))
    await load()
  }

  async function portal() {
    setBusy('portal')
    setError('')
    const { data, error } = await api.POST('/api/billing-portal', { body: { customer_id: customerId } })
    if (data) {
      window.location.href = data.url
      return
    }
    setError(errorText(error))
    setBusy('')
  }

  return (
    <section className="orders">
      <div className="orders-head">
        <h2>Gói của khách</h2>
        <button className="chip" disabled={!!busy} onClick={portal}>
          {busy === 'portal' ? 'Đang mở…' : 'Quản lý trên Stripe'}
        </button>
      </div>
      {error && <p className="error">{error}</p>}
      {subs?.length === 0 && (
        <p className="hint">
          Chưa có gói nào. Đăng ký sản phẩm định kỳ ở tab <a href="#shop">Mua hàng</a>.
        </p>
      )}
      {!!subs?.length && (
        <table>
          <tbody>
            {subs.map((s) => (
              <tr key={s.id}>
                <td>{s.product_name || s.id}</td>
                <td className="num">
                  {money(s.amount, s.currency)} / {INTERVAL_LABEL[s.interval] ?? s.interval}
                </td>
                <td>
                  <span className={`badge ${s.status === 'active' || s.status === 'trialing' ? 'paid' : 'expired'}`}>
                    {SUB_STATUS[s.status] ?? s.status}
                  </span>
                  {s.current_period_end && (
                    <div className="hint">
                      {s.cancel_at_period_end ? 'Kết thúc' : 'Gia hạn'}: {date(s.current_period_end)}
                    </div>
                  )}
                </td>
                <td>
                  {(s.status === 'active' || s.status === 'trialing') && !s.cancel_at_period_end && (
                    <button className="chip danger" disabled={!!busy} onClick={() => cancel(s)}>
                      {busy === s.id ? 'Đang huỷ…' : 'Huỷ gói'}
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <p className="hint">Nút "Quản lý trên Stripe" cần bật Customer portal một lần trong Stripe Dashboard (test mode): Settings → Billing → Customer portal.</p>
    </section>
  )
}
```

- [ ] **Step 2: `ProductsTab.tsx`**

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Product } from '../api/client'
import { INTERVAL_LABEL, money, parseVnd, showVnd } from '../format'

type Kind = 'once' | 'month' | 'year'

export function ProductsTab() {
  const [products, setProducts] = useState<Product[]>([])
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [amount, setAmount] = useState(0)
  const [kind, setKind] = useState<Kind>('once')
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/products').then(({ data, error }) => (data ? setProducts(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy('create')
    setError('')
    const { data, error } = await api.POST('/api/products', {
      body: { name: name.trim(), description: description.trim() || undefined, amount, interval: kind === 'once' ? null : kind },
    })
    setBusy('')
    if (!data) return setError(errorText(error))
    setProducts((list) => [data, ...list])
    setName('')
    setDescription('')
    setAmount(0)
  }

  async function archive(p: Product) {
    if (!window.confirm(`Ẩn "${p.name}"? Khách sẽ không mua được nữa.`)) return
    setBusy(p.id)
    setError('')
    const { error } = await api.DELETE('/api/products/{id}', { params: { path: { id: p.id } } })
    setBusy('')
    if (error) return setError(errorText(error))
    setProducts((list) => list.filter((x) => x.id !== p.id))
  }

  return (
    <>
      <form className="card" onSubmit={create}>
        <h2>Tạo sản phẩm</h2>
        <label>
          Tên
          <input value={name} maxLength={100} required onChange={(e) => setName(e.target.value)} placeholder="Áo thun" />
        </label>
        <label>
          Mô tả (không bắt buộc)
          <input value={description} maxLength={500} onChange={(e) => setDescription(e.target.value)} />
        </label>
        <div className="row">
          <label>
            Giá (VND)
            <input inputMode="numeric" required value={showVnd(amount)} onChange={(e) => setAmount(parseVnd(e.target.value))} />
          </label>
          <label>
            Loại
            <select value={kind} onChange={(e) => setKind(e.target.value as Kind)}>
              <option value="once">Một lần</option>
              <option value="month">Hàng tháng</option>
              <option value="year">Hàng năm</option>
            </select>
          </label>
        </div>
        <button className="buy" disabled={busy === 'create' || !name.trim() || amount < 1}>
          {busy === 'create' ? 'Đang tạo…' : 'Tạo sản phẩm'}
        </button>
        {error && <p className="error">{error}</p>}
      </form>
      <section className="orders">
        <h2>Đang bán</h2>
        {products.length === 0 ? (
          <p className="hint">Chưa có sản phẩm.</p>
        ) : (
          <table>
            <tbody>
              {products.map((p) => (
                <tr key={p.id}>
                  <td>{p.name}</td>
                  <td className="num">
                    {money(p.amount, p.currency)}
                    {p.interval && ` / ${INTERVAL_LABEL[p.interval]}`}
                  </td>
                  <td>
                    <button className="chip" disabled={!!busy} onClick={() => archive(p)}>
                      {busy === p.id ? 'Đang ẩn…' : 'Ẩn'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
```

- [ ] **Step 3: `CouponsTab.tsx`**

```tsx
import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Coupon } from '../api/client'
import { money, parseVnd, showVnd } from '../format'

type Duration = Coupon['duration']

const discountText = (c: Coupon) => (c.percent_off !== null ? `${c.percent_off}%` : c.amount_off !== null ? money(c.amount_off, c.currency ?? 'vnd') : '?')
const durationText = (c: Coupon) =>
  c.duration === 'once' ? 'Một lần' : c.duration === 'forever' ? 'Mãi mãi' : `${c.duration_in_months ?? '?'} tháng`

export function CouponsTab() {
  const [coupons, setCoupons] = useState<Coupon[]>([])
  const [code, setCode] = useState('')
  const [kind, setKind] = useState<'percent' | 'amount'>('percent')
  const [value, setValue] = useState(10)
  const [duration, setDuration] = useState<Duration>('once')
  const [months, setMonths] = useState(3)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/coupons').then(({ data, error }) => (data ? setCoupons(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/coupons', {
      body: {
        code: code.trim(),
        duration,
        ...(kind === 'percent' ? { percent_off: value } : { amount_off: value }),
        ...(duration === 'repeating' ? { duration_in_months: months } : {}),
      },
    })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setCoupons((list) => [data, ...list])
    setCode('')
  }

  return (
    <>
      <form className="card" onSubmit={create}>
        <h2>Tạo mã giảm giá</h2>
        <label>
          Mã (khách gõ trên trang Stripe)
          <input value={code} required pattern="[A-Za-z0-9_\-]{3,30}" onChange={(e) => setCode(e.target.value.toUpperCase())} placeholder="GIAM10" />
        </label>
        <div className="row">
          <label>
            Kiểu giảm
            <select
              value={kind}
              onChange={(e) => {
                const k = e.target.value as 'percent' | 'amount'
                setKind(k)
                setValue(k === 'percent' ? 10 : 20_000)
              }}
            >
              <option value="percent">Phần trăm</option>
              <option value="amount">Số tiền (VND)</option>
            </select>
          </label>
          <label>
            {kind === 'percent' ? 'Giảm (%)' : 'Giảm (VND)'}
            {kind === 'percent' ? (
              <input type="number" min={1} max={100} required value={value} onChange={(e) => setValue(Number(e.target.value))} />
            ) : (
              <input inputMode="numeric" required value={showVnd(value)} onChange={(e) => setValue(parseVnd(e.target.value))} />
            )}
          </label>
        </div>
        <div className="row">
          <label>
            Áp dụng
            <select value={duration} onChange={(e) => setDuration(e.target.value as Duration)}>
              <option value="once">Một lần</option>
              <option value="forever">Mãi mãi (mọi kỳ của gói)</option>
              <option value="repeating">N tháng đầu</option>
            </select>
          </label>
          {duration === 'repeating' && (
            <label>
              Số tháng
              <input type="number" min={1} max={36} required value={months} onChange={(e) => setMonths(Number(e.target.value))} />
            </label>
          )}
        </div>
        <button className="buy" disabled={busy}>{busy ? 'Đang tạo…' : 'Tạo mã'}</button>
        {error && <p className="error">{error}</p>}
      </form>
      <section className="orders">
        <h2>Mã đang dùng được</h2>
        {coupons.length === 0 ? (
          <p className="hint">Chưa có mã nào.</p>
        ) : (
          <table>
            <tbody>
              {coupons.map((c) => (
                <tr key={c.id}>
                  <td>
                    <code>{c.code}</code>
                  </td>
                  <td className="num">{discountText(c)}</td>
                  <td>{durationText(c)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
```

- [ ] **Step 4: `BalanceTab.tsx`**

```tsx
import { useEffect, useState } from 'react'
import { api, errorText, type Balance } from '../api/client'
import { dateTime, money } from '../format'

const TX_TYPE: Record<string, string> = {
  charge: 'Thu tiền',
  payment: 'Thu tiền',
  refund: 'Hoàn tiền',
  payment_refund: 'Hoàn tiền',
  stripe_fee: 'Phí Stripe',
  payout: 'Rút tiền',
  adjustment: 'Điều chỉnh',
}

export function BalanceTab() {
  const [balance, setBalance] = useState<Balance | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/balance').then(({ data, error }) => (data ? setBalance(data) : setError(errorText(error))))
  }, [])

  if (error) return <p className="error">{error}</p>
  if (!balance) return <p className="hint">Đang tải…</p>

  return (
    <>
      <section className="tiles">
        <div className="card tile">
          <span className="hint">Khả dụng</span>
          {balance.available.map((m) => (
            <strong key={m.currency}>{money(m.amount, m.currency)}</strong>
          ))}
        </div>
        <div className="card tile">
          <span className="hint">Đang chờ</span>
          {balance.pending.map((m) => (
            <strong key={m.currency}>{money(m.amount, m.currency)}</strong>
          ))}
        </div>
      </section>
      <p className="hint">Số dư tính theo tiền tệ quyết toán của tài khoản Stripe, nên có thể là USD dù khách trả VND.</p>
      <section className="orders">
        <h2>Giao dịch gần đây</h2>
        {balance.transactions.length === 0 ? (
          <p className="hint">Chưa có giao dịch.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Thời gian</th>
                <th>Loại</th>
                <th className="num">Số tiền</th>
                <th className="num">Phí</th>
                <th className="num">Thực nhận</th>
              </tr>
            </thead>
            <tbody>
              {balance.transactions.map((t) => (
                <tr key={t.id} title={t.description}>
                  <td>{dateTime(t.created)}</td>
                  <td>{TX_TYPE[t.type] ?? t.type}</td>
                  <td className="num">{money(t.amount, t.currency)}</td>
                  <td className="num">{money(t.fee, t.currency)}</td>
                  <td className="num">{money(t.net, t.currency)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
```

- [ ] **Step 5: Thêm vào cuối `frontend/src/index.css`**

```css
.tiles { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 8px; }
.tile { gap: 4px; padding: 16px; }
.tile strong { font-size: 22px; font-variant-numeric: tabular-nums; }
th { text-align: left; font-size: 12px; color: var(--muted); font-weight: 600; padding: 6px 4px; border-bottom: 1px solid var(--border); }
th.num { text-align: right; }
form.card + .orders { margin-top: 24px; }
```

- [ ] **Step 6: Build và lint**

Run: `cd frontend && npm run build && npm run lint`
Expected: PASS.

---

### Task 10: Tài liệu, chạy lại dịch vụ, kiểm tra từ đầu đến cuối

**Files:**
- Modify: `README.md`, `backend/.env.example` (lệnh `stripe listen` thêm `charge.refunded`; README liệt kê tính năng mới, lưu ý về Customer portal và tiền tệ quyết toán)

- [ ] **Step 1: Sửa lệnh `stripe listen` trong `backend/.env.example` và `README.md`**

```
stripe listen --events checkout.session.completed,checkout.session.expired,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,charge.refunded --forward-to localhost:8080/api/webhook
```

- [ ] **Step 2: Thêm mục "Tính năng" và "Lưu ý" vào `README.md`**

```markdown
## Tính năng

| Tab | Làm được gì | Stripe API |
|---|---|---|
| Đầu trang | Chọn hoặc tạo khách hàng. Mọi lần mua đều gắn với khách đó | Customers |
| Mua hàng | Mua sản phẩm một lần, đăng ký gói, hoặc trả số tiền tự nhập. Mã giảm giá nhập trên trang Stripe | Checkout Sessions |
| Đơn hàng | Xem thẻ, biên lai, lý do lỗi. Hoàn tiền một phần hoặc toàn bộ | PaymentIntents, Refunds |
| Subscription | Xem gói, huỷ cuối kỳ, mở Billing Portal | Subscriptions, Billing Portal |
| Sản phẩm | Tạo sản phẩm VND (một lần, hàng tháng, hàng năm), ẩn sản phẩm | Products, Prices |
| Mã giảm giá | Tạo mã giảm % hoặc giảm số tiền, áp dụng một lần, mãi mãi hoặc N tháng | Coupons, Promotion Codes |
| Số dư | Số dư khả dụng/đang chờ, 20 giao dịch gần nhất kèm phí | Balance, Balance Transactions |

## Lưu ý

- Billing Portal: bật một lần trong Dashboard (test mode) ở Settings → Billing → Customer portal.
- Số dư theo tiền tệ quyết toán của tài khoản (thường là USD với tài khoản ngoài Việt Nam).
- Chỉ hoàn tiền được cho đơn một lần. Đơn subscription thì huỷ gói.
```

- [ ] **Step 3: Chạy lại backend, listener (có `charge.refunded`) và frontend. Kiểm tra `whsec_` khớp `.env`.**

- [ ] **Step 4: Chạy lại toàn bộ curl ở Task 4, 5, 7.** Kiểm tra mã trạng thái và DB cho từng lệnh.

- [ ] **Step 5: Nhờ người dùng trả tiền trên trình duyệt**

1. Mua "Áo thun" với thẻ `4242 4242 4242 4242`, nhập mã `GIAM10`.
2. Đăng ký "Gói Pro" với thẻ `4242 4242 4242 4242`.

- [ ] **Step 6: Kiểm tra sau thanh toán**

```bash
curl -s "localhost:8080/api/orders?customer_id=$C"    # 2 đơn paid; áo có amount_paid = 135000, payment_intent_id; gói có subscription_id
curl -s localhost:8080/api/orders/<id áo>/payment     # visa 4242, receipt_url
curl -s -XPOST localhost:8080/api/orders/<id áo>/refund -d '{"amount":35000}'  # paid, refunded_amount 35000
curl -s -XPOST localhost:8080/api/orders/<id áo>/refund -d '{}'                # refunded, refunded_amount 135000
curl -s -XPOST localhost:8080/api/orders/<id áo>/refund -d '{}'                # 400 chỉ hoàn đơn đã trả
curl -s "localhost:8080/api/subscriptions?customer_id=$C"                      # 1 gói active, product_name "Gói Pro"
curl -s -XPOST localhost:8080/api/subscriptions/<sub_>/cancel                  # cancel_at_period_end true
curl -s localhost:8080/api/balance | head -c 600                               # có giao dịch charge và refund
```
Log backend phải có `webhook charge.refunded → pi_...: refunded 35000` và `... 135000`.
