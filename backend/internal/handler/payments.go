package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	jamsrpay "github.com/JamsrPay/jamsrpay-go"
	"github.com/shopspring/decimal"

	"jamsrpay-hosted-checkout-demo/internal/ratelimit"
)

const maxRequestBodyBytes = 64 << 10

var allowedFiatCurrencies = map[string]bool{
	"USD": true,
	"EUR": true,
	"GBP": true,
	"INR": true,
	"CAD": true,
	"CHF": true,
	"HKD": true,
	"ILS": true,
	"JPY": true,
	"PHP": true,
}

var allowedCryptoCurrencies = map[string]bool{
	"TRX":  true,
	"USDT": true,
	"BNB":  true,
	"USDC": true,
	"DAI":  true,
	"EURC": true,
	"ETH":  true,
	"POL":  true,
	"BTC":  true,
	"LTC":  true,
	"SOL":  true,
}

type createPaymentRequest struct {
	PricingAmount   string `json:"pricing_amount"`
	PricingCurrency string `json:"pricing_currency"`
}

type createPaymentResponse struct {
	ID          string `json:"id"`
	CheckoutURL string `json:"checkout_url"`
}

func (h *Handler) handleCreatePayment(w http.ResponseWriter, r *http.Request) {
	ip := ratelimit.ClientIP(r, h.cfg.TrustProxy)
	if !h.limiter.Allow(ip) {
		writeError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
		return
	}

	req, err := decodePaymentRequest(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON request body")
		return
	}

	currency, amount, err := h.validatePaymentRequest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	params := jamsrpay.CreatePaymentIntentParams{
		PricingAmount:   amount.String(),
		PricingCurrency: currency,
	}
	if h.cfg.RedirectURL != "" {
		params.RedirectURL = jamsrpay.String(h.cfg.RedirectURL)
	}

	intent, err := h.gateway.CreatePaymentIntent(r.Context(), params)
	if err != nil {
		h.writeGatewayError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, createPaymentResponse{
		ID:          intent.ID,
		CheckoutURL: intent.CheckoutURL,
	})
}

func decodePaymentRequest(w http.ResponseWriter, r *http.Request) (createPaymentRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createPaymentRequest
	if err := dec.Decode(&req); err != nil {
		return createPaymentRequest{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return createPaymentRequest{}, errors.New("unexpected trailing data")
	}
	return req, nil
}

func (h *Handler) validatePaymentRequest(req createPaymentRequest) (string, decimal.Decimal, error) {
	currency := strings.ToUpper(strings.TrimSpace(req.PricingCurrency))
	isFiat := allowedFiatCurrencies[currency]
	isCrypto := allowedCryptoCurrencies[currency]
	if !isFiat && !isCrypto {
		return "", decimal.Decimal{}, errors.New("Unsupported pricing currency")
	}

	amount, err := decimal.NewFromString(strings.TrimSpace(req.PricingAmount))
	if err != nil || !amount.IsPositive() {
		return "", decimal.Decimal{}, errors.New("Amount must be a positive number")
	}
	if isFiat && amount.LessThan(h.cfg.MinAmount) {
		return "", decimal.Decimal{}, fmt.Errorf("Minimum fiat amount is %s %s", h.cfg.MinAmount.String(), currency)
	}
	if amount.GreaterThan(h.cfg.MaxAmount) {
		return "", decimal.Decimal{}, fmt.Errorf("Maximum amount is %s", h.cfg.MaxAmount.String())
	}

	return currency, amount, nil
}

func (h *Handler) writeGatewayError(w http.ResponseWriter, err error) {
	var apiErr *jamsrpay.APIError
	if errors.As(err, &apiErr) {
		h.logger.Error("JamsrPay API error creating payment intent",
			"status", apiErr.Status,
			"code", apiErr.Code,
			"message", apiErr.Message,
		)
		if apiErr.Status >= 400 && apiErr.Status < 500 &&
			apiErr.Status != http.StatusUnauthorized &&
			apiErr.Status != http.StatusForbidden {
			writeError(w, apiErr.Status, apiErr.Message)
			return
		}
	} else {
		h.logger.Error("failed to create payment intent", "error", err)
	}
	writeError(w, http.StatusBadGateway, "Unable to create payment intent")
}
