# Thiết kế: chuyển backend sang cấu trúc `internal/` theo lớp

Ngày: 2026-12-17 · Trạng thái: đã duyệt trong chat

## Mục tiêu

Backend hiện là một package `main` phẳng gồm 13 file, và logic nghiệp vụ nằm trong handler. Ta tách nó thành các lớp có ranh giới rõ ràng, để lớp service test được bằng fake mà không cần Stripe hay Postgres.

**Không đổi:** đường dẫn, request và response JSON, mã HTTP, thông báo lỗi, schema DB, biến môi trường. Frontend và `spec.yml` giữ nguyên.

## Bố cục

```
backend/
  cmd/server/main.go        nạp config, mở DB, tạo gateway, nối repository → service → handler, chạy server
  internal/
    config/                 Config + Load() từ env (godotenv)
    model/                  kiểu dữ liệu, request kèm Validate(), lỗi; không import package nội bộ nào
    repository/             Postgres: Open() + migrate, OrderRepository
    gateway/                StripeGateway: bọc stripe-go, trả kiểu model, chuyển lỗi Stripe thành ExternalError
    service/                nghiệp vụ; phụ thuộc interface OrderStore và PaymentGateway
    handler/                HTTP: router, decode/encode, chuyển lỗi sang mã HTTP, log request
```

Chiều phụ thuộc: `handler → service → model`; `repository → model`; `gateway → model`; `cmd/server` nối mọi thứ lại. `service` không import `stripe-go` hay `pgx`.

## Lỗi

| Lỗi (`model`) | Khi nào | HTTP |
|---|---|---|
| `*ValidationError` (`model.Invalid(msg)`) | Đầu vào sai, chữ ký webhook sai, vi phạm quy tắc nghiệp vụ (vd. hoàn tiền đơn chưa trả) | 400 |
| `ErrNotFound` (bọc kèm thông báo) | Không tìm thấy đơn, hoặc đơn chưa có thanh toán | 404 |
| `*ExternalError{Msg}` | Stripe trả lỗi; body là `"Stripe: " + Msg` | 502 |
| lỗi khác | DB, lỗi không lường trước | 500, giữ thông báo hiện tại của từng route |

Handler chuyển lỗi sang mã HTTP ở một chỗ duy nhất (`writeErr`). Lỗi 500 và 502 được log.

## Interface ở lớp service

`OrderStore`: `Create(ctx, model.NewOrder) (string, error)`, `SetSession`, `Delete`, `Get` (trả `ErrNotFound` nếu không có), `List(ctx, customerID)`, `MarkPaid(ctx, sessionID, piID, subID *string, amountPaid int64)`, `MarkExpired(ctx, sessionID)`, `ApplyRefund(ctx, paymentIntentID, refundedTotal)`.

`PaymentGateway`: khách hàng (list/create), sản phẩm (list/get/create/archive), `CreateCheckoutSession(ctx, model.SessionParams) (model.Session, error)`, `PaymentDetail`, `Refund`, subscription (list/cancel), `BillingPortalURL`, mã giảm giá (list/create), `Balance`, `ParseWebhook(payload, signature) (model.WebhookEvent, error)`.

`model.WebhookEvent` chứa đúng những gì service cần (loại event, session ID, đã trả hay chưa, PaymentIntent, Subscription, `amount_total`, tổng tiền đã hoàn của charge). Nhờ vậy service không phải đọc object Stripe.

## Test

- `model`: test kiểm tra đầu vào hiện có (chuyển từ `validate_test.go`).
- `gateway`: test chuyển object Stripe sang model hiện có (chuyển từ `dto_test.go`).
- `service` (mới, dùng fake store và fake gateway):
  - Checkout: sản phẩm định kỳ dùng mode `subscription`, sản phẩm ngừng bán trả 400, Stripe lỗi thì xoá đơn.
  - Refund: các trường hợp bị chặn, không ghi số tiền thì hoàn phần còn lại, cộng dồn `refunded_amount`.
  - Webhook: session chưa trả thì bỏ qua; `paid`, `expired` và `charge.refunded` gọi đúng hàm của store.
- `handler` (mới, `httptest`): lỗi được chuyển đúng sang 400, 404, 502 và JSON `{"error": ...}`.
- Hồi quy: chạy lại các lệnh curl ở Task 4–7 của kế hoạch trước với server mới, so mã HTTP và các trường JSON với kết quả cũ.

## Quy ước (`AGENTS.md`)

- Không viết comment mới; comment có sẵn đi theo code khi code được chuyển đi.
- Làm trên nhánh `refactor/backend-internal-layout` tách từ `develop` (tạo `develop` từ `main`). Commit theo Conventional Commits với scope `api`. Mở PR vào `develop`.
- Lệnh chạy đổi thành `go run ./cmd/server`. Cập nhật README và `memory/status.md`.
