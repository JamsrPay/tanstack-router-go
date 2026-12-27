package config

import (
	"testing"
)

func TestLoadRequiresAPIKey(t *testing.T) {
	t.Setenv("JAMSRPAY_API_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JAMSRPAY_API_KEY is missing")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("JAMSRPAY_API_KEY", "apisec_test_example")
	t.Setenv("PORT", "")
	t.Setenv("MIN_AMOUNT", "")
	t.Setenv("MAX_AMOUNT", "")
	t.Setenv("REDIRECT_URL", "")
	t.Setenv("ALLOWED_ORIGINS", "")
	t.Setenv("RATE_LIMIT_PER_MIN", "")
	t.Setenv("RATE_LIMIT_BURST", "")
	t.Setenv("TRUST_PROXY", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %q", cfg.Port)
	}
	if cfg.MinAmount.String() != "1" || cfg.MaxAmount.String() != "10000" {
		t.Fatalf("unexpected amount bounds: min=%s max=%s", cfg.MinAmount, cfg.MaxAmount)
	}
	if cfg.TrustProxy {
		t.Fatal("expected TrustProxy to default to false")
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Fatalf("expected 2 default origins, got %v", cfg.AllowedOrigins)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"max less than min", map[string]string{"MIN_AMOUNT": "100", "MAX_AMOUNT": "10"}},
		{"non-positive min", map[string]string{"MIN_AMOUNT": "0"}},
		{"invalid redirect url", map[string]string{"REDIRECT_URL": "javascript:alert(1)"}},
		{"invalid rate limit", map[string]string{"RATE_LIMIT_PER_MIN": "-1"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("JAMSRPAY_API_KEY", "apisec_test_example")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}
