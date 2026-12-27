package handler

import (
	"log/slog"
	"net/http"

	"github.com/rs/cors"

	"jamsrpay-hosted-checkout-demo/internal/config"
	"jamsrpay-hosted-checkout-demo/internal/gateway"
	"jamsrpay-hosted-checkout-demo/internal/ratelimit"
)

// Dependencies groups all collaborators required by HTTP handlers.
type Dependencies struct {
	Config  config.Config
	Gateway gateway.Client
	Limiter *ratelimit.IPLimiter
	Logger  *slog.Logger
}

// Handler serves the demo REST API.
type Handler struct {
	cfg     config.Config
	gateway gateway.Client
	limiter *ratelimit.IPLimiter
	logger  *slog.Logger
}

// NewRouter registers routes and wraps them with strict CORS middleware.
func NewRouter(deps Dependencies) http.Handler {
	h := &Handler{
		cfg:     deps.Config,
		gateway: deps.Gateway,
		limiter: deps.Limiter,
		logger:  deps.Logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.handleHealth)
	mux.HandleFunc("GET /api/assets", h.handleListAssets)
	mux.HandleFunc("POST /api/payments", h.handleCreatePayment)

	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins: deps.Config.AllowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders: []string{"Content-Type"},
		MaxAge:         600,
	})

	return corsMiddleware.Handler(mux)
}
