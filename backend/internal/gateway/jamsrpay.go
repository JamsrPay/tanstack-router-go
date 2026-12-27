package gateway

import (
	"context"
	"sync"
	"time"

	jamsrpay "github.com/JamsrPay/jamsrpay-go"
)

const defaultAssetsCacheTTL = 5 * time.Minute

// Client defines the subset of JamsrPay operations used by the demo backend.
type Client interface {
	CreatePaymentIntent(ctx context.Context, params jamsrpay.CreatePaymentIntentParams) (*jamsrpay.PaymentIntent, error)
	ListAssets(ctx context.Context) ([]jamsrpay.Asset, error)
}

type assetsCache struct {
	mu        sync.Mutex
	ttl       time.Duration
	now       func() time.Time
	items     []jamsrpay.Asset
	expiresAt time.Time
}

func newAssetsCache(ttl time.Duration, now func() time.Time) assetsCache {
	if now == nil {
		now = time.Now
	}
	return assetsCache{ttl: ttl, now: now}
}

func (c *assetsCache) getOrLoad(ctx context.Context, loader func(context.Context) ([]jamsrpay.Asset, error)) ([]jamsrpay.Asset, error) {
	c.mu.Lock()
	if c.items != nil && c.now().Before(c.expiresAt) {
		cached := c.items
		c.mu.Unlock()
		return cached, nil
	}
	c.mu.Unlock()

	items, err := loader(ctx)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.items = items
	c.expiresAt = c.now().Add(c.ttl)
	c.mu.Unlock()
	return items, nil
}

// JamsrPayClient adapts the official jamsrpay-go SDK with in-memory asset caching.
type JamsrPayClient struct {
	sdk   *jamsrpay.Client
	cache assetsCache
}

// NewJamsrPayClient wraps an initialized JamsrPay SDK client.
func NewJamsrPayClient(sdk *jamsrpay.Client) *JamsrPayClient {
	return &JamsrPayClient{
		sdk:   sdk,
		cache: newAssetsCache(defaultAssetsCacheTTL, time.Now),
	}
}

func (c *JamsrPayClient) CreatePaymentIntent(
	ctx context.Context,
	params jamsrpay.CreatePaymentIntentParams,
) (*jamsrpay.PaymentIntent, error) {
	return c.sdk.PaymentIntents.Create(ctx, params)
}

func (c *JamsrPayClient) ListAssets(ctx context.Context) ([]jamsrpay.Asset, error) {
	return c.cache.getOrLoad(ctx, func(ctx context.Context) ([]jamsrpay.Asset, error) {
		return c.sdk.Assets.List(ctx)
	})
}
