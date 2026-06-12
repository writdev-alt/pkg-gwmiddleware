package gwmiddleware

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/turahe/pkg/logger"
	"github.com/turahe/pkg/response"
)

// IPWhitelist allows loopback/private IPs without a DB check; other IPs must match the whitelist repository.
func IPWhitelist(repo IPWhitelistRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.WithContext(c)
		ipText := strings.TrimSpace(c.ClientIP())
		log.Infof("ip_whitelist: start ip=%s", ipText)

		ip, err := netip.ParseAddr(ipText)
		if err != nil {
			log.Errorf("ip_whitelist: parse addr failed err=%v", err)
			c.Abort()
			response.FailWithDetailed(c, http.StatusForbidden, response.ServiceCodeAuth, "ip", nil, "IP is not whitelisted")
			return
		}

		if ip.IsLoopback() || ip.IsPrivate() {
			log.Infof("ip_whitelist: loopback or private ip=%s", ipText)
			c.Next()
			return
		}

		allowed, err := repo.IsAllowed(c.Request.Context(), ip, time.Now())
		if err != nil {
			log.Errorf("ip_whitelist: lookup failed err=%v", err)
		}
		if allowed {
			log.Infof("ip_whitelist: allowed ip=%s", ipText)
			c.Next()
			return
		}

		c.Abort()
		response.FailWithDetailed(c, http.StatusForbidden, response.ServiceCodeAuth, "ip", nil, "IP is not whitelisted")
	}
}
