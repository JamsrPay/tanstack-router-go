package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"
)

const (
	defaultPort       = "8080"
	defaultMinAmount  = "1"
	defaultMaxAmount  = "10000"
	defaultRatePerMin = 10
	defaultRateBurst  = 5
)

var defaultAllowedOrigins = []string{
	"http://localhost:7002",
	"http://localhost:5173",
}

// Config holds all runtime settings for the demo backend.
type Config struct {
	Port           string
	APIKey         string
	BaseURL        string
	AllowedOrigins []string
	RedirectURL    string
	MinAmount      decimal.Decimal
	MaxAmount      decimal.Decimal
	RatePerMin     int
	RateBurst      int
	TrustProxy     bool
}

// Load reads and validates configuration from environment variables (and an optional local .env file).
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("failed to load .env file: %w", err)
	}

	apiKey := strings.TrimSpace(os.Getenv("JAMSRPAY_API_KEY"))
	if apiKey == "" {
		return Config{}, errors.New("JAMSRPAY_API_KEY is required")
	}

	port := envOrDefault("PORT", defaultPort)

	minAmount, err := parsePositiveDecimalEnv("MIN_AMOUNT", defaultMinAmount)
	if err != nil {
		return Config{}, err
	}

	maxAmount, err := parsePositiveDecimalEnv("MAX_AMOUNT", defaultMaxAmount)
	if err != nil {
		return Config{}, err
	}
	if maxAmount.LessThan(minAmount) {
		return Config{}, fmt.Errorf("invalid MAX_AMOUNT %q: must be >= MIN_AMOUNT (%s)", maxAmount, minAmount)
	}

	redirectURL := strings.TrimSpace(os.Getenv("REDIRECT_URL"))
	if redirectURL != "" {
		if err := validateHTTPURL(redirectURL); err != nil {
			return Config{}, fmt.Errorf("invalid REDIRECT_URL %q: %w", redirectURL, err)
		}
	}

	ratePerMin, err := parsePositiveIntEnv("RATE_LIMIT_PER_MIN", defaultRatePerMin)
	if err != nil {
		return Config{}, err
	}

	rateBurst, err := parsePositiveIntEnv("RATE_LIMIT_BURST", defaultRateBurst)
	if err != nil {
		return Config{}, err
	}

	allowedOrigins := parseOrigins(os.Getenv("ALLOWED_ORIGINS"))
	if len(allowedOrigins) == 0 {
		allowedOrigins = defaultAllowedOrigins
	}

	return Config{
		Port:           port,
		APIKey:         apiKey,
		BaseURL:        strings.TrimSpace(os.Getenv("JAMSRPAY_BASE_URL")),
		AllowedOrigins: allowedOrigins,
		RedirectURL:    redirectURL,
		MinAmount:      minAmount,
		MaxAmount:      maxAmount,
		RatePerMin:     ratePerMin,
		RateBurst:      rateBurst,
		TrustProxy:     parseBoolEnv("TRUST_PROXY"),
	}, nil
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parsePositiveDecimalEnv(key, fallback string) (decimal.Decimal, error) {
	raw := envOrDefault(key, fallback)
	v, err := decimal.NewFromString(raw)
	if err != nil || !v.IsPositive() {
		return decimal.Decimal{}, fmt.Errorf("invalid %s %q: must be a positive decimal", key, raw)
	}
	return v, nil
}

func parsePositiveIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a positive integer", key, raw)
	}
	return v, nil
}

func parseBoolEnv(key string) bool {
	v := strings.TrimSpace(os.Getenv(key))
	return strings.EqualFold(v, "true") || v == "1"
}

func parseOrigins(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func validateHTTPURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("must be an http(s) URL")
	}
	return nil
}
