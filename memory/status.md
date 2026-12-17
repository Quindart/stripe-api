# Trạng thái

Cập nhật khi công việc làm thay đổi trạng thái dự án. Cập nhật lần cuối: 2026-12-17.

## Đang làm

<!-- Task dài cần tách phiên: ghi tiến độ và bước tiếp theo ở đây, xoá khi xong. -->

- Không có.

## Backend (`backend/`, Go)

### Đã xong

- 17 route theo `spec.yml`: khách hàng, sản phẩm, checkout (payment và subscription), đơn hàng, chi tiết thanh toán, hoàn tiền, subscription, Billing Portal, mã giảm giá, số dư, webhook
- Bảng `orders` ở Supabase Postgres, tự tạo và tự thêm cột khi khởi động; bật RLS
- Webhook `checkout.session.completed|expired|async_payment_succeeded|async_payment_failed` và `charge.refunded`
- Cấu trúc `cmd/server` + `internal/{config, model, repository, gateway, service, handler}`; service phụ thuộc interface `OrderStore`/`PaymentGateway` (PR `refactor/backend-internal-layout` → `develop`)
- Test: kiểm tra đầu vào (`model`), chuyển object Stripe và parse webhook có chữ ký (`gateway`), nghiệp vụ checkout/hoàn tiền/webhook bằng fake (`service`), chuyển lỗi sang mã HTTP (`handler`)
- Đã kiểm tra với Stripe test mode: mua có mã giảm giá, hoàn tiền một phần rồi toàn bộ, đăng ký và huỷ gói, phiên hết hạn

### Tiếp theo

1. Test tích hợp cho `repository` với Postgres (hiện chỉ kiểm tra qua curl hồi quy)

### Thiếu sót đã biết

- Code có comment tiếng Việt, viết trước khi có rule "không viết comment mới" trong `AGENTS.md`
- Danh sách không phân trang (tối đa 50 bản ghi; số dư 20 giao dịch; subscription 20)

## Frontend (`frontend/`, React + Vite)

### Đã xong

- 6 tab: Mua hàng, Đơn hàng, Subscription, Sản phẩm, Mã giảm giá, Số dư; chọn hoặc tạo khách hàng ở đầu trang
- Gọi API qua `openapi-fetch`, kiểu sinh từ `spec.yml` (`npm run gen:api`); `npm run build` qua
- Ảnh chụp các màn hình trong `docs/screenshots/`, dùng trong README

### Tiếp theo

- Chưa ghi nhận. Cập nhật khi có kế hoạch.

### Thiếu sót đã biết

- Lint còn 2 cảnh báo `set-state-in-effect` trong `OrdersTab.tsx` (báo nhầm: `setState` chạy sau `await`)
- `frontend/README.md` vẫn là bản mẫu của Vite

## Repo

- Public tại https://github.com/Quindart/stripe-api; nhánh `main` và `develop` (tạo 2026-12-17 theo quy ước `AGENTS.md`); commit đầu được push thẳng lên `main` trước khi có `AGENTS.md`
- `AGENTS.md`, `CLAUDE.md`, `.github/`, `memory/decisions.md` và `memory/lessons.md` được chép từ repo Threadly, chưa commit; `AGENTS.md` trỏ tới `docs/rules/coding-guidelines.md` (chưa có trong repo). Trong `memory/` mới commit `status.md` và `project-context.md`
- Các mục **(cần xác nhận)** trong [project-context.md](./project-context.md) cần chủ dự án xem lại

## Rủi ro

- Test secret key Stripe từng xuất hiện trong log phiên chat; nên rotate trên Stripe Dashboard
- Số dư tài khoản tính theo USD (tiền tệ quyết toán), dễ gây nhầm khi so với số tiền VND của đơn
