# Thiết kế: mở rộng Stripe sandbox (khách hàng, sản phẩm, subscription, mã giảm giá, hoàn tiền, số dư)

Ngày: 2026-12-17 · Trạng thái: đã duyệt trong chat, chờ duyệt file

## Mục tiêu

Ứng dụng hiện có Checkout (số tiền tự nhập, VND) và webhook cập nhật bảng `orders` ở Supabase. Mở rộng để test được trong Stripe test mode:

1. Hoàn tiền và xem chi tiết thanh toán
2. Số dư tài khoản
3. Sản phẩm (một lần, định kỳ) và khách hàng
4. Subscription và mã giảm giá

## Quyết định chính

- **Nguồn dữ liệu:** mọi thứ mới đọc thẳng từ Stripe API. Supabase chỉ giữ `orders`, được thêm cột.
- **Sản phẩm:** tạo và ẩn ngay trên frontend.
- **Khách hàng:** chọn hoặc tạo khách trên app (không đăng nhập). Mọi lần mua đều gắn `customer_id`.
- **Kiến trúc:** một trang React chia tab bằng hash URL, không thêm thư viện. Backend tách mỗi nhóm một file `.go`. `spec.yml` vẫn là nguồn chung của API. Không có endpoint chuyển tiếp chung sang Stripe.

## API (`spec.yml`)

| Endpoint | Hành vi | Stripe |
|---|---|---|
| `GET /api/customers` | 50 khách gần nhất: `id, name, email, created` | `Customers.List` |
| `POST /api/customers {name, email}` | Bắt buộc có email hợp lệ, tên tuỳ chọn | `Customers.Create` |
| `GET /api/products` | Sản phẩm đang active có `default_price`: `id, name, description, price_id, amount, currency, interval (null\|month\|year)` | `Products.List` expand `data.default_price` |
| `POST /api/products {name, description?, amount, interval?}` | `amount` 1..99.999.999 VND, `interval` ∈ {null, month, year} | `Products.Create` với `default_price_data` (có `recurring` nếu có interval) |
| `DELETE /api/products/{id}` | Ẩn sản phẩm (`active=false`), trả 204 | `Products.Update` |
| `POST /api/checkout` | Body `{customer_id, product_id}` **hoặc** `{customer_id, amount, description?}`. Có `customer_id` là bắt buộc. Sản phẩm định kỳ dùng `mode=subscription`, còn lại `payment`. Luôn bật `allow_promotion_codes` | `CheckoutSessions.Create` |
| `GET /api/orders?customer_id=` | 50 đơn gần nhất, lọc theo khách nếu có | (DB) |
| `GET /api/orders/{id}` | Như cũ, thêm các cột mới | (DB) |
| `GET /api/orders/{id}/payment` | Chỉ cho đơn `payment` có `payment_intent_id`: `status, card_brand, card_last4, receipt_url, failure_message, refunds[]`. Đơn khác trả 404 | `PaymentIntents.Retrieve` expand `latest_charge` + `Refunds.List` |
| `POST /api/orders/{id}/refund {amount?}` | Chỉ cho đơn `mode=payment`, `status=paid`. Không ghi `amount` thì hoàn phần còn lại. Cập nhật DB ngay từ kết quả Stripe trả về | `Refunds.Create` |
| `GET /api/subscriptions?customer_id=` | `customer_id` bắt buộc: `id, status, product_name, amount, interval, current_period_end, cancel_at_period_end`. Ở API version mới, `current_period_end` nằm ở subscription item (`items.data[0]`) |  `Subscriptions.List` (status=all) expand price.product |
| `POST /api/subscriptions/{id}/cancel` | Huỷ ở cuối kỳ (`cancel_at_period_end=true`) | `Subscriptions.Update` |
| `POST /api/billing-portal {customer_id}` | Trả `{url}`. Lỗi cấu hình portal hiện nguyên văn thông báo của Stripe | `BillingPortalSessions.Create` |
| `GET /api/coupons` | Promotion code active: `id, code, percent_off, amount_off, duration, duration_in_months` | `PromotionCodes.List` expand coupon |
| `POST /api/coupons {code, percent_off \| amount_off, duration, duration_in_months?}` | Phải có đúng một trong hai `percent_off` (1..100) hoặc `amount_off` (VND). `duration` ∈ once/forever/repeating, `repeating` thì bắt buộc có `duration_in_months` | `Coupons.Create` + `PromotionCodes.Create` |
| `GET /api/balance` | `available[], pending[]` (amount + currency) và 20 giao dịch: `id, type, amount, fee, net, currency, created, description` | `Balance.Retrieve` + `BalanceTransactions.List` |

Lỗi từ Stripe trả 502 kèm `{"error": "Stripe: <msg>"}`. Lỗi dữ liệu đầu vào trả 400. Không tìm thấy trả 404.

Số dư hiện theo tiền tệ quyết toán của tài khoản (có thể là USD), frontend định dạng theo `currency`. Lưu ý đơn vị: VND, JPY, ... không có số lẻ, còn các tiền tệ khác thì Stripe tính theo đơn vị nhỏ nhất, nên phải chia 100.

## Dữ liệu (`orders`)

Thêm cột bằng `ALTER TABLE orders ADD COLUMN IF NOT EXISTS` khi backend khởi động:

| Cột | Kiểu | Ý nghĩa |
|---|---|---|
| `customer_id` | text null | `cus_...` |
| `product_id` | text null | `prod_...`, trống khi nhập số tiền tự do |
| `mode` | text not null default `'payment'` | `payment` \| `subscription` |
| `payment_intent_id` | text null | từ Session lúc thanh toán xong |
| `subscription_id` | text null | từ Session lúc thanh toán xong |
| `amount_paid` | bigint null | `amount_total` của Session (sau mã giảm giá) |
| `refunded_amount` | bigint not null default 0 | tổng tiền đã hoàn |

`status` có thêm `refunded` (khi hoàn hết). Hoàn một phần thì vẫn là `paid`, còn `refunded_amount > 0`.

## Webhook

- `checkout.session.completed` / `async_payment_succeeded`: như cũ, lưu thêm `payment_intent_id`, `subscription_id`, `amount_paid`.
- `charge.refunded` (mới): tìm đơn theo `payment_intent`, đặt `refunded_amount = charge.amount_refunded`. Bằng `amount_paid` (hoặc `amount` nếu chưa có `amount_paid`) thì chuyển `status='refunded'`.
- Lệnh `stripe listen` (README, `.env.example`) thêm `charge.refunded`.

## Ngoài phạm vi

- Hoàn tiền cho đơn subscription (dùng huỷ gói thay thế).
- Lưu các kỳ gia hạn subscription vào DB (đọc trực tiếp từ Stripe).
- Phân trang quá 50 hoặc 20 bản ghi.
- Đăng nhập và phân quyền: đây là sandbox chạy trên máy.

## Frontend

- `App.tsx`: khung trang, ô chọn khách (lưu `localStorage`), tab theo `location.hash`, khung kết quả `?order_id=` giữ nguyên.
- `src/components/`: `CustomerPicker`, `ShopTab` (thẻ sản phẩm + form số tiền tự do), `OrdersTab` (danh sách, bấm vào để xem chi tiết + form hoàn tiền), `SubscriptionsTab`, `ProductsTab`, `CouponsTab`, `BalanceTab`, `Result`.
- `src/format.ts`: định dạng tiền theo tiền tệ (có hay không có số lẻ).
- Tất cả gọi API qua `openapi-fetch` với kiểu sinh từ `spec.yml`.

## Backend

- `customers.go`, `products.go`, `checkout.go`, `orders.go` (gồm payment và refund), `subscriptions.go`, `coupons.go`, `balance.go`, `webhook.go`.
- `validate.go`: các hàm kiểm tra đầu vào thuần (không cần mạng), có unit test.
- `main.go`: đăng ký route mới.

## Kiểm thử

1. `go test ./...`: kiểm tra đầu vào và hàm chuyển dữ liệu.
2. curl qua Stripe test mode: tạo khách, sản phẩm một lần, sản phẩm hàng tháng, mã giảm giá, Checkout cho cả hai mode, đọc số dư, danh sách sản phẩm, mã và subscription. Kiểm tra DB sau mỗi bước.
3. Người dùng thanh toán 2 lần trên trình duyệt (đơn thường + gói tháng), sau đó kiểm tra webhook, chi tiết thanh toán, hoàn tiền (một phần rồi phần còn lại) và huỷ gói.
4. `npm run build` (tsc) và `npm run lint`.
