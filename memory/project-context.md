# Ngữ cảnh dự án

> Suy ra từ repo (`spec.yml`, `README.md`, [thiết kế](../docs/superpowers/specs/2026-12-17-stripe-features-design.md)). Các mục đánh dấu **(cần xác nhận)** là giả định mà chủ dự án cần kiểm tra lại.

## Mục đích

Stripe sandbox là ứng dụng full-stack để thử các API của Stripe ở **test mode** với tiền VND: thanh toán một lần, subscription, mã giảm giá, hoàn tiền, khách hàng, sản phẩm và số dư tài khoản. Repo gồm backend Go (`backend/`), frontend React + Vite (`frontend/`) và hợp đồng OpenAPI chung (`spec.yml`). Repo public: https://github.com/Quindart/stripe-api.

## Đối tượng người dùng

- Lập trình viên muốn học hoặc thử nghiệm tích hợp Stripe (Checkout, webhook, Billing) trước khi đưa vào sản phẩm thật. **(cần xác nhận)**
- Người đọc repo public cần ví dụ chạy được, có ảnh chụp màn hình và tài liệu tiếng Anh.

## Tính năng cốt lõi

| Màn hình | Tính năng | Stripe API |
|---|---|---|
| Đầu trang | Chọn hoặc tạo khách hàng; mọi giao dịch gắn với khách đó | Customers |
| Mua hàng | Mua sản phẩm một lần, đăng ký gói, hoặc trả số tiền tự nhập; nhập mã giảm giá trên trang Stripe | Checkout Sessions |
| Đơn hàng | Xem thẻ, biên lai, lý do lỗi; hoàn tiền một phần hoặc toàn bộ | PaymentIntents, Refunds |
| Subscription | Xem gói, huỷ cuối kỳ, mở Billing Portal | Subscriptions, Billing Portal |
| Sản phẩm | Tạo sản phẩm VND (một lần, tháng, năm), ẩn sản phẩm | Products, Prices |
| Mã giảm giá | Giảm % hoặc số tiền; một lần, mãi mãi hoặc N tháng | Coupons, Promotion Codes |
| Số dư | Số dư khả dụng/đang chờ, 20 giao dịch gần nhất kèm phí | Balance, Balance Transactions |

Dữ liệu: bảng `orders` lưu ở Supabase Postgres (trạng thái do webhook `checkout.session.*` và `charge.refunded` cập nhật); mọi dữ liệu khác đọc thẳng từ Stripe API.

## Nguyên tắc

- `spec.yml` là nguồn chuẩn của API: sửa spec trước, frontend sinh kiểu từ spec, backend làm theo.
- Webhook là nguồn sự thật cho trạng thái thanh toán; trang kết quả chỉ hỏi lại backend.
- Chỉ dùng test mode; không commit secret (`backend/.env`).
- VND không có số lẻ: `amount` là số đồng, tối đa 99.999.999.
- Giao diện tiếng Việt; README và tài liệu công khai tiếng Anh.
- Không thêm dependency khi chưa cần.

## Ngoài phạm vi

- Thanh toán thật (live mode), đăng nhập và phân quyền: app chỉ chạy trên máy để thử nghiệm.
- Hoàn tiền cho đơn subscription (dùng huỷ gói thay thế); lưu các kỳ gia hạn subscription vào DB.
- Connect, Invoicing, Terminal, Issuing, Radar.

## Tiêu chí thành công

- Chạy được toàn bộ luồng ở test mode: mua (có mã giảm giá) → webhook đặt `paid` → xem chi tiết → hoàn tiền một phần rồi toàn bộ; đăng ký gói → huỷ cuối kỳ.
- `go test ./...` và `npm run build` đều qua; kiểu frontend luôn khớp `spec.yml`.
- Người mới clone repo làm theo README là chạy được trong vài phút. **(cần xác nhận)**
