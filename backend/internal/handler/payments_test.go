package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	jamsrpay "github.com/JamsrPay/jamsrpay-go"
	"github.com/shopspring/decimal"

	"jamsrpay-hosted-checkout-demo/internal/config"
	"jamsrpay-hosted-checkout-demo/internal/gateway"
	"jamsrpay-hosted-checkout-demo/internal/ratelimit"
)

type fakeGateway struct {
	createFn func(ctx context.Context, params jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error)
	assetsFn func(ctx context.Context) ([]jamsrpay.Asset, error)
}

func (f *fakeGateway) CreatePaymentIntent(ctx context.Context, params jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error) {
	return f.createFn(ctx, params)
}

func (f *fakeGateway) ListAssets(ctx context.Context) ([]jamsrpay.Asset, error) {
	return f.assetsFn(ctx)
}

func newTestRouter(gw gateway.Client, ratePerMin, rateBurst int) http.Handler {
	return NewRouter(Dependencies{
		Config: config.Config{
			AllowedOrigins: []string{"https://demo.jamsrpay.com"},
			RedirectURL:    "https://demo.jamsrpay.com",
			MinAmount:      decimal.RequireFromString("1"),
			MaxAmount:      decimal.RequireFromString("10000"),
			RatePerMin:     ratePerMin,
			RateBurst:      rateBurst,
		},
		Gateway: gw,
		Limiter: ratelimit.NewIPLimiter(ratePerMin, rateBurst),
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func TestHandleHealth(t *testing.T) {
	r := newTestRouter(&fakeGateway{}, 10, 5)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestHandleListAssets(t *testing.T) {
	gw := &fakeGateway{
		assetsFn: func(context.Context) ([]jamsrpay.Asset, error) {
			return []jamsrpay.Asset{{ID: jamsrpay.AssetUSDT, Symbol: "USDT", Name: "Tether", Logo: "<svg/>"}}, nil
		},
	}
	r := newTestRouter(gw, 10, 5)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestHandleCreatePaymentValidationAndSuccess(t *testing.T) {
	var gotParams jamsrpay.CreatePaymentIntentParams
	gw := &fakeGateway{
		createFn: func(_ context.Context, params jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error) {
			gotParams = params
			return &jamsrpay.PaymentIntent{
				ID:          "pi_123",
				CheckoutURL: "https://pay.jamsrpay.com/p/pi_123",
			}, nil
		},
	}
	r := newTestRouter(gw, 60, 20)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(`{"pricing_amount":"49.99","pricing_currency":"usd"}`))
	req.Header.Set("Origin", "https://demo.jamsrpay.com")
	req.RemoteAddr = "1.2.3.4:1234"
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://demo.jamsrpay.com" {
		t.Fatalf("expected CORS allow origin header, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if gotParams.PricingCurrency != "USD" || gotParams.PricingAmount != "49.99" {
		t.Fatalf("unexpected params: %+v", gotParams)
	}
	if gotParams.RedirectURL == nil || *gotParams.RedirectURL != "https://demo.jamsrpay.com" {
		t.Fatalf("expected server-controlled redirect_url, got %+v", gotParams.RedirectURL)
	}

	var resp createPaymentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ID != "pi_123" || resp.CheckoutURL != "https://pay.jamsrpay.com/p/pi_123" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(`{"pricing_amount":"0.001","pricing_currency":"BTC"}`))
	req.RemoteAddr = "1.2.3.4:1234"
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for fractional BTC, got %d (%s)", rec.Code, rec.Body.String())
	}

	cases := []struct {
		name string
		body string
	}{
		{"unsupported currency", `{"pricing_amount":"10","pricing_currency":"XYZ"}`},
		{"below fiat min", `{"pricing_amount":"0.5","pricing_currency":"USD"}`},
		{"above max", `{"pricing_amount":"10001","pricing_currency":"USD"}`},
		{"negative amount", `{"pricing_amount":"-5","pricing_currency":"USD"}`},
		{"unknown field", `{"pricing_amount":"10","pricing_currency":"USD","redirect_url":"https://evil.test"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(tc.body))
			req.Header.Set("Origin", "https://evil.test")
			req.RemoteAddr = "1.2.3.4:1234"
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", rec.Code)
			}
			if rec.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("disallowed origin must not receive CORS header")
			}
		})
	}
}

func TestHandleCreatePaymentMasksUpstreamAuthErrors(t *testing.T) {
	gw := &fakeGateway{
		createFn: func(context.Context, jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error) {
			return nil, &jamsrpay.APIError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "bad secret key"}
		},
	}
	r := newTestRouter(gw, 10, 5)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(`{"pricing_amount":"10","pricing_currency":"USD"}`))
	req.RemoteAddr = "2.2.2.2:1234"
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 to mask upstream auth failure, got %d", rec.Code)
	}
}

func TestHandleCreatePaymentRateLimit(t *testing.T) {
	gw := &fakeGateway{
		createFn: func(context.Context, jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error) {
			return &jamsrpay.PaymentIntent{ID: "pi_1", CheckoutURL: "https://pay.jamsrpay.com/p/pi_1"}, nil
		},
	}
	r := newTestRouter(gw, 1, 1)

	req1 := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(`{"pricing_amount":"10","pricing_currency":"USD"}`))
	req1.RemoteAddr = "9.9.9.9:1234"
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first request: expected 201, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/payments", bytes.NewBufferString(`{"pricing_amount":"10","pricing_currency":"USD"}`))
	req2.RemoteAddr = "9.9.9.9:1234"
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: expected 429, got %d", rec2.Code)
	}
}
