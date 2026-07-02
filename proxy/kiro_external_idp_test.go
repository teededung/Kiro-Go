package proxy

import (
	"kiro-go/config"
	"net/http"
	"testing"
)

func TestApplyKiroBaseHeadersExternalIdpSendsTokenType(t *testing.T) {
	account := &config.Account{
		AccessToken: "azure-access-token",
		AuthMethod:  "external_idp",
		MachineId:   "machine-xyz",
	}
	req, err := http.NewRequest("POST", "https://codewhisperer.us-east-1.amazonaws.com/ListAvailableProfiles", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	applyKiroBaseHeaders(req, account, buildRuntimeHeaderValues(account, "codewhisperer.us-east-1.amazonaws.com"))

	if got := req.Header.Get("TokenType"); got != "EXTERNAL_IDP" {
		t.Fatalf("expected TokenType=EXTERNAL_IDP, got %q", got)
	}
}

func TestApplyKiroBaseHeadersNonExternalIdpOmitsTokenType(t *testing.T) {
	for _, method := range []string{"idc", "social", ""} {
		account := &config.Account{AccessToken: "tok", AuthMethod: method, MachineId: "m"}
		req, err := http.NewRequest("POST", "https://codewhisperer.us-east-1.amazonaws.com/ListAvailableProfiles", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		applyKiroBaseHeaders(req, account, buildRuntimeHeaderValues(account, "codewhisperer.us-east-1.amazonaws.com"))
		if got := req.Header.Get("TokenType"); got != "" {
			t.Fatalf("auth method %q should not set TokenType, got %q", method, got)
		}
	}
}