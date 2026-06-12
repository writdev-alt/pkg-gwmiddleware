package gwmiddleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type mockIPWhitelistRepo struct {
	allowed bool
	err     error
	called  bool
	gotIP   netip.Addr
}

func (m *mockIPWhitelistRepo) IsAllowed(_ context.Context, ip netip.Addr, _ time.Time) (bool, error) {
	m.called = true
	m.gotIP = ip
	return m.allowed, m.err
}

type mockApiKeyRepo struct {
	info         ApiKeyInfo
	getErr       error
	updateErr    error
	updateCalled bool
	lastUsedID   uint64
}

func (m *mockApiKeyRepo) GetByKeyAndValidAt(_ context.Context, _ string, _ time.Time) (ApiKeyInfo, error) {
	return m.info, m.getErr
}

func (m *mockApiKeyRepo) UpdateLastUsedAt(_ context.Context, id uint64, _ time.Time) error {
	m.updateCalled = true
	m.lastUsedID = id
	return m.updateErr
}

func runMiddleware(t *testing.T, mw gin.HandlerFunc, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	router := gin.New()
	router.Use(mw)
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}
