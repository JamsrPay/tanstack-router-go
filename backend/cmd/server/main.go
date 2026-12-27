package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	jamsrpay "github.com/JamsrPay/jamsrpay-go"

	"jamsrpay-hosted-checkout-demo/internal/config"
	"jamsrpay-hosted-checkout-demo/internal/gateway"
	"jamsrpay-hosted-checkout-demo/internal/handler"
	"jamsrpay-hosted-checkout-demo/internal/ratelimit"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration error", "error", err)
		os.Exit(1)
	}

	var opts []jamsrpay.ClientOption
	if cfg.BaseURL != "" {
		opts = append(opts, jamsrpay.WithBaseURL(cfg.BaseURL))
	}
	sdkClient, err := jamsrpay.NewClient(cfg.APIKey, opts...)
	if err != nil {
		logger.Error("failed to initialize JamsrPay SDK client", "error", err)
		os.Exit(1)
	}

	router := handler.NewRouter(handler.Dependencies{
		Config:  cfg,
		Gateway: gateway.NewJamsrPayClient(sdkClient),
		Limiter: ratelimit.NewIPLimiter(cfg.RatePerMin, cfg.RateBurst),
		Logger:  logger,
	})

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting hosted checkout demo backend",
			"addr", httpServer.Addr,
			"environment", sdkClient.Environment,
			"base_url", sdkClient.BaseURL,
			"allowed_origins", cfg.AllowedOrigins,
		)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}
