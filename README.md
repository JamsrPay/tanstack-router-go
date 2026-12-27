# JamsrPay Hosted Checkout Demo (TanStack Router + Go)

Standalone demo showing how to integrate JamsrPay Hosted Checkout safely:

- **`backend/`** (`demo-api.jamsrpay.com` / `demo-sandbox-api.jamsrpay.com`) — Go `net/http` server using the official [`jamsrpay-go`](https://github.com/JamsrPay/jamsrpay-go) SDK. Holds `JAMSRPAY_API_KEY` server-side only, enforces CORS allowlisting, per-IP rate limiting, and amount/currency validation.
- **`frontend/`** (`demo.jamsrpay.com` / `demo-sandbox.jamsrpay.com`) — Standalone Vite + TanStack Router app styled identically to JamsrPay's checkout portal. Never holds any API key.

## Flow

1. Buyer fills Amount + Currency in `frontend/` (Fiat or Crypto).
2. `frontend/` calls `POST {VITE_API_URL}/api/payments`.
3. `backend/` validates input, calls `client.PaymentIntents.Create(...)` with `JAMSRPAY_API_KEY`, and returns `{ id, checkout_url }`.
4. `frontend/` redirects the browser to `checkout_url` (`pay.jamsrpay.com/p/<id>` or `pay-sandbox.jamsrpay.com/p/<id>`).

## Local Development

### 1. Start the Go backend

```bash
cd backend
cp .env.example .env
# Set JAMSRPAY_API_KEY (apisec_test_* for sandbox, apisec_live_* for production)
set -a && source .env && set +a
go run ./cmd/server
```

Runs on `http://localhost:8080`.

### 2. Start the frontend

```bash
cd frontend
cp .env.example .env
bun install
bun run dev
```

Runs on `http://localhost:7002`.

## Backend Endpoints

- `GET /healthz` — health check
- `GET /api/assets` — active crypto currencies (cached 5 minutes)
- `POST /api/payments` — creates a PaymentIntent (`{ "pricing_amount": "49.99", "pricing_currency": "USD" }`) and returns `{ "id": "...", "checkout_url": "..." }`

## Production Notes

- Set `ALLOWED_ORIGINS` to your exact frontend origin (e.g. `https://demo.jamsrpay.com`).
- Set `TRUST_PROXY=true` only when running behind a reverse proxy that strips client-supplied `X-Real-IP` / `X-Forwarded-For` headers.
- Set `REDIRECT_URL` server-side so callers cannot supply arbitrary redirect targets.
