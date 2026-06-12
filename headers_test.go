package gwmiddleware

import (
	"net/http"
	"testing"
)

func TestRequireHeaders_AllPresent(t *testing.T) {
	w := runMiddleware(t, RequireHeaders("X-A", "X-B"), "", map[string]string{
		"X-A": "one",
		"X-B": "two",
	})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireHeaders_MissingHeader(t *testing.T) {
	w := runMiddleware(t, RequireHeaders("X-A", "X-B"), "", map[string]string{
		"X-A": "one",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}

func TestRequireHeaders_EmptyHeader(t *testing.T) {
	w := runMiddleware(t, RequireHeaders("X-A"), "", map[string]string{
		"X-A": "   ",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}

func TestRequireMerchantAPIHeaders(t *testing.T) {
	w := runMiddleware(t, RequireMerchantAPIHeaders(), "", map[string]string{
		HeaderMerchantID:  "1",
		HeaderPayMethodID: "2",
		HeaderUserID:      "3",
	})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireMerchantAPIHeaders_MissingUserID(t *testing.T) {
	w := runMiddleware(t, RequireMerchantAPIHeaders(), "", map[string]string{
		HeaderMerchantID:  "1",
		HeaderPayMethodID: "2",
	})

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}
}
