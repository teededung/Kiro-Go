package config

import "testing"

func TestNormalizeExternalIdpAccountBackfillsAzureMetadata(t *testing.T) {
	account := Account{
		AuthMethod: "external_idp",
		ClientID:   "770186cb-6f63-4eb2-92e4-115e796ef02f",
		UserId:     "https://login.microsoftonline.com/1f44574f-f8aa-40cf-8e43-e6bff9b4298a/v2.0/user",
	}
	if !NormalizeExternalIdpAccount(&account) {
		t.Fatal("expected normalization to apply changes")
	}
	wantEndpoint := "https://login.microsoftonline.com/1f44574f-f8aa-40cf-8e43-e6bff9b4298a/oauth2/v2.0/token"
	if account.TokenEndpoint != wantEndpoint {
		t.Fatalf("tokenEndpoint=%q want %q", account.TokenEndpoint, wantEndpoint)
	}
	if account.IssuerURL == "" {
		t.Fatal("expected issuerUrl to be backfilled")
	}
	if account.Scopes == "" {
		t.Fatal("expected scopes to be backfilled")
	}
}