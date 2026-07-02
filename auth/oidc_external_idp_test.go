package auth

import (
	"io"
	"kiro-go/config"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestRefreshExternalIdpTokenUsesFormPost(t *testing.T) {
	if err := config.Init(filepath.Join(t.TempDir(), "config.json")); err != nil {
		t.Fatalf("init config: %v", err)
	}
	var gotMethod, gotContentType, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`))
	}))
	defer server.Close()

	account := &config.Account{
		AuthMethod:    "external_idp",
		RefreshToken:  "rt-1",
		ClientID:      "client-1",
		TokenEndpoint: server.URL,
		Scopes:        "scope-a scope-b",
	}
	accessToken, refreshToken, expiresAt, profileArn, err := RefreshToken(account)
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if accessToken != "new-access" || refreshToken != "new-refresh" || expiresAt == 0 || profileArn != "" {
		t.Fatalf("unexpected refresh result: access=%q refresh=%q expires=%d profileArn=%q", accessToken, refreshToken, expiresAt, profileArn)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method=%s", gotMethod)
	}
	if !strings.Contains(gotContentType, "application/x-www-form-urlencoded") {
		t.Fatalf("content-type=%q", gotContentType)
	}
	for _, want := range []string{"client_id=client-1", "grant_type=refresh_token", "refresh_token=rt-1", "scope=scope-a+scope-b"} {
		if !strings.Contains(gotBody, want) {
			t.Fatalf("body missing %q: %q", want, gotBody)
		}
	}
}