package gwmiddleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAPIKey_NilRepoServiceUnavailable(t *testing.T) {
	w := runMiddleware(t, APIKey(nil, APIKeyConfig{}), "", nil)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusServiceUnavailable)
	}
}

func TestAPIKey_MissingHeader(t *testing.T) {
	repo := &mockApiKeyRepo{}
	w := runMiddleware(t, APIKey(repo, APIKeyConfig{}), "", nil)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}

func TestAPIKey_InvalidKey(t *testing.T) {
	repo := &mockApiKeyRepo{getErr: errors.New("not found")}
	w := runMiddleware(t, APIKey(repo, APIKeyConfig{}), "", map[string]string{
		DefaultAPIKeyHeader: "bad-key",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}

func TestAPIKey_InactiveKey(t *testing.T) {
	repo := &mockApiKeyRepo{info: ApiKeyInfo{ID: 0}}
	w := runMiddleware(t, APIKey(repo, APIKeyConfig{}), "", map[string]string{
		DefaultAPIKeyHeader: "inactive-key",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}

func TestAPIKey_ValidKeySetsContext(t *testing.T) {
	record := map[string]string{"key": "value"}
	repo := &mockApiKeyRepo{
		info: ApiKeyInfo{
			ID:         42,
			MerchantID: 7,
			Record:     record,
		},
	}

	router := gin.New()
	router.Use(APIKey(repo, APIKeyConfig{Header: "X-CUSTOM-KEY"}))
	router.GET("/", func(c *gin.Context) {
		merchantID, ok := GetMerchantID(c)
		if !ok || merchantID != 7 {
			t.Fatalf("merchantID = %d, ok = %v", merchantID, ok)
		}
		gotRecord, ok := GetApiKeyRecord(c)
		if !ok {
			t.Fatal("expected api key record in context")
		}
		gotMap, ok := gotRecord.(map[string]string)
		if !ok || gotMap["key"] != "value" {
			t.Fatalf("record = %#v", gotRecord)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-CUSTOM-KEY", "valid-key")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestAPIKey_UpdateUsage(t *testing.T) {
	repo := &mockApiKeyRepo{
		info: ApiKeyInfo{ID: 99, MerchantID: 1},
	}
	w := runMiddleware(t, APIKey(repo, APIKeyConfig{UpdateUsage: true}), "", map[string]string{
		DefaultAPIKeyHeader: "valid-key",
	})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if !repo.updateCalled || repo.lastUsedID != 99 {
		t.Fatalf("updateCalled = %v, lastUsedID = %d", repo.updateCalled, repo.lastUsedID)
	}
}

func TestAPIKey_DefaultHeaderName(t *testing.T) {
	repo := &mockApiKeyRepo{
		info: ApiKeyInfo{ID: 1, MerchantID: 2},
	}
	_ = runMiddleware(t, APIKey(repo, APIKeyConfig{}), "", map[string]string{
		DefaultAPIKeyHeader: "valid-key",
	})

	if repo.info.ID != 1 {
		t.Fatalf("expected lookup with default header")
	}
}
