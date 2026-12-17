# Stripe test-mode sandbox (VND)

A small full-stack playground for trying out Stripe in **test mode** with Vietnamese đồng: one-time payments, subscriptions, promotion codes, refunds, customers, products and account balance. Orders are stored in Supabase Postgres. Everything else is read live from the Stripe API.

The UI is in Vietnamese. Screenshots are below.

```
spec.yml    OpenAPI contract shared by both sides. The frontend generates its types from it.
backend/    Go: cmd/server (entry point) and internal/{config, model, repository, gateway, service, handler}. The orders table is created and migrated on start.
frontend/   React + Vite: talks to the API through openapi-fetch (types in src/api/schema.d.ts).
docs/       Design spec, implementation plan and screenshots.
```

## Screenshots

| | |
|---|---|
| **Shop**: pick a customer, buy a one-time product, subscribe to a plan or pay a custom amount<br>![Shop](docs/screenshots/01-shop.png) | **Stripe Checkout**: hosted payment page with the `GIAM10` promotion code applied<br>![Stripe Checkout](docs/screenshots/00-stripe-checkout.png) |
| **Payment result**: shown when Stripe redirects back, polled until the webhook arrives<br>![Payment result](docs/screenshots/02-payment-result.png) | **Orders**: the selected customer's orders with status, discount and partial refunds<br>![Orders](docs/screenshots/03-orders.png) |
| **Order detail**: card brand, last 4 digits, receipt link, refund history and a refund form<br>![Order detail](docs/screenshots/04-order-detail.png) | **Subscriptions**: active plans, renewal or end date, cancel at period end, Billing Portal<br>![Subscriptions](docs/screenshots/05-subscriptions.png) |
| **Products**: create VND products (one-time, monthly, yearly) and archive them<br>![Products](docs/screenshots/06-products.png) | **Promotion codes**: percent or fixed-amount discounts, once, forever or for N months<br>![Promotion codes](docs/screenshots/07-coupons.png) |
| **Balance**: available and pending balance plus recent transactions with Stripe fees<br>![Balance](docs/screenshots/08-balance.png) | |

## Features

| Screen | What you can do | Stripe API |
|---|---|---|
| Header | Pick or create a customer. Every purchase is attached to that customer | Customers |
| Shop | Buy a one-time product, subscribe to a recurring one, or pay any amount. Promotion codes are entered on the Stripe page | Checkout Sessions |
| Orders | See card details, receipt and failure reason. Refund part or all of a payment | PaymentIntents, Refunds |
| Subscriptions | List plans, cancel at period end, open the Billing Portal | Subscriptions, Billing Portal |
| Products | Create VND products (one-time, monthly, yearly), archive products | Products, Prices |
| Promotion codes | Create percent or fixed-amount codes, valid once, forever or for N months | Coupons, Promotion Codes |
| Balance | Available and pending balance, the 20 latest transactions with fees | Balance, Balance Transactions |

## Requirements

- Go 1.26+, Node 24+
- A Stripe account in test mode and the [Stripe CLI](https://docs.stripe.com/stripe-cli)
- A Supabase project (or any Postgres)

## Setup

Copy `backend/.env.example` to `backend/.env` and fill in:

| Variable | Where to find it |
|---|---|
| `STRIPE_SECRET_KEY` | Stripe Dashboard → Developers → API keys (test mode) → Secret key (`sk_test_...`) |
| `STRIPE_WEBHOOK_SECRET` | Printed by `stripe listen` (`whsec_...`), see below |
| `DATABASE_URL` | Supabase → Connect → Session pooler URI (port 5432, works over IPv4) |
| `FRONTEND_URL` | Defaults to `http://localhost:5173` |

## Run (3 terminals)

```bash
# 1. Backend
cd backend && go run ./cmd/server

# 2. Forward Stripe webhooks to your machine
stripe listen --events checkout.session.completed,checkout.session.expired,checkout.session.async_payment_succeeded,checkout.session.async_payment_failed,charge.refunded \
  --forward-to localhost:8080/api/webhook
# If the printed whsec_... differs from STRIPE_WEBHOOK_SECRET, update backend/.env and restart the backend.

# 3. Frontend: regenerates types from spec.yml, then open http://localhost:5173
cd frontend && npm install && npm run dev
```

Test card: `4242 4242 4242 4242` with any future expiry date and any CVC. Declined card: `4000 0000 0000 0002`. More cards are listed in the [Stripe testing docs](https://docs.stripe.com/testing).

## Backend layout

| Package | Responsibility |
|---|---|
| `cmd/server` | Loads config, opens the database, wires repository → services → handler, starts the HTTP server |
| `internal/config` | Reads environment variables (and `backend/.env`) |
| `internal/model` | Domain types, request validation, error types; imports no other internal package |
| `internal/repository` | Postgres: schema migration and `OrderRepository` |
| `internal/gateway` | `StripeGateway`: wraps stripe-go, returns model types, turns Stripe errors into `ExternalError` |
| `internal/service` | Business rules (checkout, refunds, webhooks, catalog, billing). Depends only on the `OrderStore` and `PaymentGateway` interfaces, so it is tested with fakes |
| `internal/handler` | HTTP routes, JSON decoding, and the single place where errors become status codes (400 / 404 / 502 / 500) |

Dependencies point inwards: `handler → service → model`, with `repository` and `gateway` implementing the service interfaces.

## How a payment flows

1. `POST /api/checkout {customer_id, product_id}` or `{customer_id, amount}` saves a `pending` order and creates a Checkout Session. Recurring products use `mode=subscription`. VND has no minor unit, so `amount` is in đồng.
2. The browser goes to Stripe. After paying, Stripe redirects to `/?order_id=...`. After cancelling, it redirects to `/?order_id=...&canceled=1`.
3. The `checkout.session.completed` webhook marks the order `paid` and stores `payment_intent_id`, `subscription_id` and `amount_paid` (after discounts). The result screen polls `GET /api/orders/{id}` every 2 seconds until the order is no longer `pending`.
4. `POST /api/orders/{id}/refund` refunds immediately. The `charge.refunded` webhook keeps the refunded total in sync, including refunds made from the Stripe Dashboard.

## API

The full contract is in [`spec.yml`](spec.yml).

| Endpoint | Purpose |
|---|---|
| `GET/POST /api/customers` | List and create customers |
| `GET/POST /api/products`, `DELETE /api/products/{id}` | List, create and archive products |
| `POST /api/checkout` | Create an order and a Checkout Session |
| `GET /api/orders?customer_id=`, `GET /api/orders/{id}` | Orders from Postgres |
| `GET /api/orders/{id}/payment` | Card, receipt and refunds from Stripe |
| `POST /api/orders/{id}/refund` | Partial or full refund |
| `GET /api/subscriptions?customer_id=`, `POST /api/subscriptions/{id}/cancel` | Subscriptions, cancel at period end |
| `POST /api/billing-portal` | Billing Portal session URL |
| `GET/POST /api/coupons` | Promotion codes |
| `GET /api/balance` | Balance and recent transactions |
| `POST /api/webhook` | Stripe webhooks (called by Stripe only) |

## Notes

- Stripe needs a total of at least about 0.50 USD (≈ 13,000 ₫). Below that, the error from Stripe is shown on the form and the order is not kept.
- The balance is in the account's settlement currency, which is usually USD for accounts outside Vietnam, even when customers pay in VND.
- Only one-time payments can be refunded from the app. For subscriptions, cancel the plan instead.
- If the Billing Portal button returns an error, save the default portal settings once in the Dashboard (test mode): Settings → Billing → Customer portal.

## Changing the API

Edit `spec.yml`, then the model, service and handler in `backend/internal/`, then run `npm run gen:api` (or restart `npm run dev`). TypeScript will point out every place in the frontend that has to change.

```bash
cd backend && go test ./...      # model validation, Stripe mapping and webhooks, services with fakes, handler error mapping
cd frontend && npm run build     # type-checks against spec.yml
```
