// Package oauth ports src/api/https/{createOAuthURL,getOAuthToken}.ts — the
// HTTPS helpers the JS SDK uses for Neurosity-mediated OAuth flows. The SDK
// does NOT implement an OAuth provider; it proxies through Neurosity Cloud
// Functions.
package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/cjbrown822/neurosity-sdk-go/cloud"
	"github.com/cjbrown822/neurosity-sdk-go/internal/httpx"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// CreateURL builds the Neurosity OAuth authorization URL.
func CreateURL(ctx context.Context, cfg cloud.Config, hc *httpx.Client, c types.OAuthConfig) (string, error) {
	base := cfg.FunctionsBaseURL()
	q := url.Values{}
	q.Set("client_id", c.ClientID)
	if c.ClientSecret != "" {
		q.Set("client_secret", c.ClientSecret)
	}
	q.Set("response_type", string(c.ResponseType))
	q.Set("redirect_uri", c.RedirectURI)
	q.Set("scope", strings.Join(c.Scope, ","))
	q.Set("state", c.State)
	q.Set("redirect", "false")
	full := base + "/authorize/entry?" + q.Encode()

	var resp struct {
		URL string `json:"url"`
	}
	if err := hc.DoJSON(ctx, "GET", full, nil, nil, &resp); err != nil {
		return "", fmt.Errorf("createOAuthURL: %w", err)
	}
	return base + resp.URL, nil
}

// GetToken exchanges an OAuthQuery for an access token via the Neurosity
// Functions /getOAuthRefreshToken + /token pipeline. Mirrors the JS flow.
func GetToken(ctx context.Context, cfg cloud.Config, hc *httpx.Client, q types.OAuthQuery) (string, error) {
	base := cfg.FunctionsBaseURL()

	// Step 1: fetch refresh token.
	var refreshWrap struct {
		Data string `json:"data"`
	}
	if err := hc.DoJSON(ctx, "POST", base+"/getOAuthRefreshToken", nil, q, &refreshWrap); err != nil {
		return "", fmt.Errorf("getOAuthRefreshToken: %w", err)
	}

	// Step 2: exchange for an access token.
	body := map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": refreshWrap.Data,
		"client_id":     q.ClientID,
		"client_secret": q.ClientSecret,
	}
	var tokenResp struct {
		Data string `json:"data"`
	}
	if err := hc.DoJSON(ctx, "POST", base+"/token", nil, body, &tokenResp); err != nil {
		return "", fmt.Errorf("/token: %w", err)
	}
	// The /token endpoint wraps access_token in a JSON string. Unwrap.
	var inner struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal([]byte(tokenResp.Data), &inner); err != nil {
		return "", fmt.Errorf("parse token response: %w", err)
	}
	return inner.AccessToken, nil
}
