package gwmiddleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/turahe/pkg/response"
)

// Merchant integration headers (gateway → production services).
const (
	HeaderMerchantID  = "X-MERCHANT-ID"
	HeaderUserID      = "X-USER-ID"
	HeaderPayMethodID = "X-PAY-METHOD-ID"
)

// MerchantAPIHeaders lists required headers on merchant API routes.
var MerchantAPIHeaders = []string{
	HeaderMerchantID,
	HeaderPayMethodID,
	HeaderUserID,
}

// RequireHeaders aborts with 422 when any listed header is missing or empty.
func RequireHeaders(headers ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, name := range headers {
			if strings.TrimSpace(c.GetHeader(name)) == "" {
				response.FailWithDetailed(c, http.StatusUnprocessableEntity, response.ServiceCodeAuth, response.CaseCodeValidationError, nil, name+" header is required")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// RequireMerchantAPIHeaders requires X-MERCHANT-ID, X-PAY-METHOD-ID, and X-USER-ID.
func RequireMerchantAPIHeaders() gin.HandlerFunc {
	return RequireHeaders(MerchantAPIHeaders...)
}
