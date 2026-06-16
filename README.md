# github.com/writdev-alt/pkg/gwmiddleware

Shared Gin middleware for the IlonaPay **API gateway** — merchant API key validation, IP whitelisting, and required integration headers.

## Install

Monorepo (local development):

```go
// go.mod
replace github.com/writdev-alt/pkg/gwmiddleware => ../api-service/pkg/gwmiddleware

require github.com/writdev-alt/pkg/gwmiddleware v0.0.0
```

From `api-service/api-gateway`:

```go
replace github.com/writdev-alt/pkg/gwmiddleware => ../pkg/gwmiddleware
```

See [../README.md](../README.md) for other `replace` paths and published pseudo-versions.

## Middleware

| Function | Description |
|----------|-------------|
| `APIKey(repo, cfg)` | Validates `X-API-KEY` (configurable), loads merchant context |
| `IPWhitelist(repo)` | Allows loopback/private IPs; checks global whitelist for public IPs |
| `RequireHeaders(names...)` | Returns 422 when any header is missing or blank |
| `RequireMerchantAPIHeaders()` | Requires `X-MERCHANT-ID`, `X-PAY-METHOD-ID`, `X-USER-ID` |

### Context helpers (after `APIKey`)

| Function | Description |
|----------|-------------|
| `GetMerchantID(c)` | `merchant_id` from validated API key |
| `GetApiKeyRecord(c)` | Opaque repository record (`any`) stored on the context |

## Usage

```go
import sharedmw "github.com/writdev-alt/pkg/gwmiddleware"

r := gin.New()

// Merchant routes proxied to production services
r.Use(sharedmw.RequireMerchantAPIHeaders())

// Optional: validate merchant API key from site DB
r.Use(sharedmw.APIKey(apiKeyRepo, sharedmw.APIKeyConfig{
    Header:      sharedmw.DefaultAPIKeyHeader, // "X-API-KEY"
    UpdateUsage: true,
}))

// Optional: global IP whitelist (loopback/private always allowed)
r.Use(sharedmw.IPWhitelist(ipWhitelistRepo))
```

Implement repository interfaces in the gateway service:

```go
type apiKeyRepo struct { /* site DB api_keys */ }

func (r *apiKeyRepo) GetByKeyAndValidAt(ctx context.Context, key string, at time.Time) (sharedmw.ApiKeyInfo, error) { ... }
func (r *apiKeyRepo) UpdateLastUsedAt(ctx context.Context, id uint64, at time.Time) error { ... }

type ipWhitelistRepo struct { /* ip_whitelists */ }

func (r *ipWhitelistRepo) IsAllowed(ctx context.Context, ip netip.Addr, at time.Time) (bool, error) { ... }
```

`ApiKeyInfo.Record` can hold your gateway-specific entity; use `GetApiKeyRecord` downstream if needed.

## Headers

| Constant | Value |
|----------|-------|
| `HeaderMerchantID` | `X-MERCHANT-ID` |
| `HeaderPayMethodID` | `X-PAY-METHOD-ID` |
| `HeaderUserID` | `X-USER-ID` |
| `DefaultAPIKeyHeader` | `X-API-KEY` |

## Behaviour notes

- **IP whitelist** — `127.0.0.1`, `10.x`, `172.16–31.x`, and `192.168.x` skip the DB lookup. Public IPs must match `IPWhitelistRepository.IsAllowed`. Lookup errors are treated as deny (403).
- **API key** — Missing header → 422. Invalid/expired key → 422. Nil repository → 503. When `UpdateUsage` is true, `last_used_at` is updated with a 300ms timeout (`APIKeyUsageUpdateTimeout`).
- **Require headers** — Whitespace-only values count as missing.

## Tests

```bash
cd api-service/pkg/gwmiddleware
go test ./...
```

Unit tests use mocked repositories and do not require MySQL or Redis.

## Used in this repo

- **api-gateway** — `RequireMerchantAPIHeaders()` on merchant API routes (`/api/v2/wallets`, `/api/v2/qris`, etc.)

`APIKey` and `IPWhitelist` are intended for gateway wiring with `api-gateway` repository adapters.
