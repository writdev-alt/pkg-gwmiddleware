package gwmiddleware

import (
	"errors"
	"net/http"
	"testing"
)

func TestIPWhitelist_LoopbackAllowedWithoutRepoLookup(t *testing.T) {
	repo := &mockIPWhitelistRepo{}
	w := runMiddleware(t, IPWhitelist(repo), "127.0.0.1:12345", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if repo.called {
		t.Fatal("expected repo lookup to be skipped for loopback")
	}
}

func TestIPWhitelist_PrivateAllowedWithoutRepoLookup(t *testing.T) {
	repo := &mockIPWhitelistRepo{}
	w := runMiddleware(t, IPWhitelist(repo), "10.0.0.5:12345", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if repo.called {
		t.Fatal("expected repo lookup to be skipped for private IP")
	}
}

func TestIPWhitelist_PublicAllowedByRepo(t *testing.T) {
	repo := &mockIPWhitelistRepo{allowed: true}
	w := runMiddleware(t, IPWhitelist(repo), "203.0.113.10:12345", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if !repo.called {
		t.Fatal("expected repo lookup for public IP")
	}
	if repo.gotIP.String() != "203.0.113.10" {
		t.Fatalf("repo ip = %s, want 203.0.113.10", repo.gotIP)
	}
}

func TestIPWhitelist_PublicDenied(t *testing.T) {
	repo := &mockIPWhitelistRepo{allowed: false}
	w := runMiddleware(t, IPWhitelist(repo), "203.0.113.10:12345", nil)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
	}
}

func TestIPWhitelist_RepoErrorDenied(t *testing.T) {
	repo := &mockIPWhitelistRepo{err: errors.New("db down")}
	w := runMiddleware(t, IPWhitelist(repo), "203.0.113.10:12345", nil)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
	}
}

func TestIPWhitelist_InvalidIPDenied(t *testing.T) {
	repo := &mockIPWhitelistRepo{}
	w := runMiddleware(t, IPWhitelist(repo), "not-an-ip:12345", nil)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
	}
	if repo.called {
		t.Fatal("expected repo lookup to be skipped for invalid IP")
	}
}
