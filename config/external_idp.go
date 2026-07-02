package config

import (
	"fmt"
	"regexp"
	"strings"
)

var azureTenantFromUserID = regexp.MustCompile(`login\.microsoftonline\.com/([0-9a-f-]{36})/`)

// NormalizeExternalIdpAccount fills Azure/Entra refresh metadata when an
// external_idp account was imported before those fields were persisted.
func NormalizeExternalIdpAccount(account *Account) bool {
	if account == nil || !strings.EqualFold(strings.TrimSpace(account.AuthMethod), "external_idp") {
		return false
	}

	changed := false
	if strings.TrimSpace(account.IssuerURL) == "" {
		if issuer := issuerURLFromUserID(account.UserId); issuer != "" {
			account.IssuerURL = issuer
			changed = true
		}
	}
	if strings.TrimSpace(account.TokenEndpoint) == "" {
		if endpoint := tokenEndpointFromIssuer(account.IssuerURL); endpoint != "" {
			account.TokenEndpoint = endpoint
			changed = true
		}
	}
	if strings.TrimSpace(account.Scopes) == "" && strings.TrimSpace(account.ClientID) != "" {
		account.Scopes = defaultExternalIdpScopes(account.ClientID)
		changed = true
	}
	return changed
}

func issuerURLFromUserID(userID string) string {
	match := azureTenantFromUserID.FindStringSubmatch(strings.TrimSpace(userID))
	if len(match) < 2 {
		return ""
	}
	return fmt.Sprintf("https://login.microsoftonline.com/%s/v2.0", match[1])
}

func tokenEndpointFromIssuer(issuerURL string) string {
	issuerURL = strings.TrimSpace(issuerURL)
	if issuerURL == "" {
		return ""
	}
	issuerURL = strings.TrimSuffix(issuerURL, "/")
	if strings.HasSuffix(issuerURL, "/v2.0") {
		return strings.TrimSuffix(issuerURL, "/v2.0") + "/oauth2/v2.0/token"
	}
	return issuerURL + "/oauth2/v2.0/token"
}

func defaultExternalIdpScopes(clientID string) string {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return ""
	}
	api := "api://" + clientID
	return api + "/codewhisperer:conversations " + api + "/codewhisperer:completions offline_access"
}