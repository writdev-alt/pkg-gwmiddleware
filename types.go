package gwmiddleware

import (
	"context"
	"net/netip"
	"time"
)

type contextKey string

const (
	contextKeyMerchantID contextKey = "merchant_id"
	contextKeyApiKey     contextKey = "api_key"
)

// DefaultAPIKeyHeader is the default request header carrying the merchant API key.
const DefaultAPIKeyHeader = "X-API-KEY"

const APIKeyUsageUpdateTimeout = 300 * time.Millisecond

// ApiKeyInfo is the validated key context stored on the Gin request.
type ApiKeyInfo struct {
	ID         uint64
	MerchantID uint64
	Record     any
}

// APIKeyConfig configures API key middleware.
type APIKeyConfig struct {
	Header      string
	UpdateUsage bool
}

// ApiKeyRepository validates merchant API keys (typically site DB api_keys table).
type ApiKeyRepository interface {
	GetByKeyAndValidAt(ctx context.Context, key string, at time.Time) (ApiKeyInfo, error)
	UpdateLastUsedAt(ctx context.Context, id uint64, at time.Time) error
}

// IPWhitelistRepository checks whether a client IP is globally whitelisted.
type IPWhitelistRepository interface {
	IsAllowed(ctx context.Context, ip netip.Addr, at time.Time) (bool, error)
}
