package gateway

import (
	"context"
	"testing"
	"time"

	jamsrpay "github.com/JamsrPay/jamsrpay-go"
)

func TestAssetsCacheCachesAndExpires(t *testing.T) {
	current := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	cache := newAssetsCache(5*time.Minute, func() time.Time { return current })

	calls := 0
	loader := func(context.Context) ([]jamsrpay.Asset, error) {
		calls++
		return []jamsrpay.Asset{{ID: jamsrpay.AssetUSDT, Symbol: "USDT"}}, nil
	}

	if _, err := cache.getOrLoad(context.Background(), loader); err != nil {
		t.Fatalf("first load failed: %v", err)
	}
	current = current.Add(2 * time.Minute)
	if _, err := cache.getOrLoad(context.Background(), loader); err != nil {
		t.Fatalf("cached load failed: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 loader call before TTL expiry, got %d", calls)
	}

	current = current.Add(4 * time.Minute)
	if _, err := cache.getOrLoad(context.Background(), loader); err != nil {
		t.Fatalf("expired load failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 loader calls after TTL expiry, got %d", calls)
	}
}
