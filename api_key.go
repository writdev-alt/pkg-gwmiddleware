package gwmiddleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/turahe/pkg/logger"
	"github.com/turahe/pkg/response"
)

// APIKey validates the header against the api_keys table and attaches merchant context.
func APIKey(repo ApiKeyRepository, cfg APIKeyConfig) gin.HandlerFunc {
	if cfg.Header == "" {
		cfg.Header = DefaultAPIKeyHeader
	}
	return func(c *gin.Context) {
		log := logger.WithContext(c)
		if repo == nil {
			log.Errorf("api_key: repository is nil")
			c.AbortWithStatusJSON(503, gin.H{"error": "api key validation unavailable"})
			return
		}
		key := c.GetHeader(cfg.Header)
		if key == "" {
			log.Errorf("api_key: header %s is empty", cfg.Header)
			c.Abort()
			response.ValidationErrorSimple(c, response.ServiceCodeAuth, "apiKey", "API key is required")
			return
		}

		now := time.Now()
		info, err := repo.GetByKeyAndValidAt(c.Request.Context(), key, now)
		if err != nil {
			log.Errorf("api_key: lookup failed err=%v", err)
			c.Abort()
			response.ValidationErrorSimple(c, response.ServiceCodeAuth, "apiKey", "invalid or expired API key")
			return
		}
		if info.ID == 0 {
			log.Errorf("api_key: key not found or inactive")
			c.Abort()
			response.ValidationErrorSimple(c, response.ServiceCodeAuth, "apiKey", "invalid or expired API key")
			return
		}

		if cfg.UpdateUsage {
			updateCtx, cancel := context.WithTimeout(c.Request.Context(), APIKeyUsageUpdateTimeout)
			if err := repo.UpdateLastUsedAt(updateCtx, info.ID, now); err != nil {
				log.Errorf("api_key: update last_used_at failed err=%v", err)
			}
			cancel()
		}

		log.Infof("api_key: merchant_id=%d api_key_id=%d", info.MerchantID, info.ID)
		c.Set(string(contextKeyMerchantID), info.MerchantID)
		c.Set(string(contextKeyApiKey), info.Record)
		c.Next()
	}
}

// GetMerchantID returns the merchant_id set by APIKey middleware.
func GetMerchantID(c *gin.Context) (merchantID uint64, ok bool) {
	v, ok := c.Get(string(contextKeyMerchantID))
	if !ok {
		return 0, false
	}
	id, ok := v.(uint64)
	return id, ok
}

// GetApiKeyRecord returns the repository record stored by APIKey middleware (service-specific type).
func GetApiKeyRecord(c *gin.Context) (any, bool) {
	return c.Get(string(contextKeyApiKey))
}
