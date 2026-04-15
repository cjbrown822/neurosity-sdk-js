package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/cjbrown822/neurosity-sdk-go/internal/httpx"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Auth owns Firebase authentication state (ID token, refresh token, UID).
// It talks to Google Identity Toolkit REST APIs and handles background refresh.
type Auth struct {
	cfg  Config
	http *httpx.Client

	mu           sync.RWMutex
	idToken      string
	refreshToken string
	uid          string
	expiresAt    time.Time
	claims       types.UserClaims

	// callableFunc lets Login() with an API key invoke
	// createCustomTokenForApiKey — wired by NewClient.
	callableFunc func(ctx context.Context, name string, body, out any) error
}

// NewAuth builds an Auth bound to the given config.
func NewAuth(cfg Config, http *httpx.Client) *Auth {
	return &Auth{cfg: cfg, http: http}
}

// identityToolkitURL returns the GIT URL for a given endpoint.
func (a *Auth) identityToolkitURL(endpoint string) string {
	return "https://identitytoolkit.googleapis.com/v1/accounts:" + endpoint + "?key=" + a.cfg.APIKey
}

type signInResponse struct {
	IDToken      string `json:"idToken"`
	LocalID      string `json:"localId"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    string `json:"expiresIn"` // seconds, as string
}

// Login authenticates with the first populated credential form.
func (a *Auth) Login(ctx context.Context, c types.Credentials) error {
	switch c.Kind() {
	case "emailPassword":
		return a.signInWithPassword(ctx, c.Email, c.Password)
	case "customToken":
		return a.signInWithCustomToken(ctx, c.CustomToken)
	case "oauth":
		return a.signInWithIdp(ctx, c.IDToken, c.ProviderID)
	case "apiKey":
		return a.signInWithAPIKey(ctx, c.APIKey)
	}
	return errors.New("auth: credentials must set one of {email,password}, customToken, {idToken,providerId}, or apiKey")
}

func (a *Auth) signInWithPassword(ctx context.Context, email, password string) error {
	body := map[string]any{"email": email, "password": password, "returnSecureToken": true}
	var resp signInResponse
	if err := a.http.DoJSON(ctx, "POST", a.identityToolkitURL("signInWithPassword"), nil, body, &resp); err != nil {
		return fmt.Errorf("signInWithPassword: %w", err)
	}
	return a.store(resp)
}

func (a *Auth) signInWithCustomToken(ctx context.Context, token string) error {
	body := map[string]any{"token": token, "returnSecureToken": true}
	var resp signInResponse
	if err := a.http.DoJSON(ctx, "POST", a.identityToolkitURL("signInWithCustomToken"), nil, body, &resp); err != nil {
		return fmt.Errorf("signInWithCustomToken: %w", err)
	}
	return a.store(resp)
}

func (a *Auth) signInWithIdp(ctx context.Context, idToken, providerID string) error {
	body := map[string]any{
		"postBody":            "id_token=" + idToken + "&providerId=" + providerID,
		"requestUri":          "http://localhost",
		"returnIdpCredential": true,
		"returnSecureToken":   true,
	}
	var resp signInResponse
	if err := a.http.DoJSON(ctx, "POST", a.identityToolkitURL("signInWithIdp"), nil, body, &resp); err != nil {
		return fmt.Errorf("signInWithIdp: %w", err)
	}
	return a.store(resp)
}

// signInWithAPIKey calls the createCustomTokenForApiKey cloud function, then
// signs in with the returned custom token.
func (a *Auth) signInWithAPIKey(ctx context.Context, apiKey string) error {
	if a.callableFunc == nil {
		return errors.New("auth: cloud functions client not wired")
	}
	var out types.CreateCustomTokenForAPIKeyResponse
	if err := a.callableFunc(ctx, "createCustomTokenForApiKey", map[string]string{"apiKey": apiKey}, &out); err != nil {
		return fmt.Errorf("createCustomTokenForApiKey: %w", err)
	}
	return a.signInWithCustomToken(ctx, out.CustomToken)
}

func (a *Auth) store(resp signInResponse) error {
	secs, err := strconv.Atoi(resp.ExpiresIn)
	if err != nil {
		secs = 3600
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.idToken = resp.IDToken
	a.refreshToken = resp.RefreshToken
	a.uid = resp.LocalID
	a.expiresAt = time.Now().Add(time.Duration(secs) * time.Second)
	a.claims = decodeClaims(resp.IDToken)
	return nil
}

// IDToken returns the current Firebase ID token, refreshing if it expires
// within the next minute.
func (a *Auth) IDToken(ctx context.Context) (string, error) {
	a.mu.RLock()
	tok, exp, refresh := a.idToken, a.expiresAt, a.refreshToken
	a.mu.RUnlock()
	if tok == "" {
		return "", errors.New("auth: not logged in")
	}
	if time.Until(exp) > time.Minute {
		return tok, nil
	}
	if refresh == "" {
		return tok, nil
	}
	return a.refresh(ctx)
}

type refreshResponse struct {
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    string `json:"expires_in"`
	UserID       string `json:"user_id"`
}

func (a *Auth) refresh(ctx context.Context) (string, error) {
	a.mu.RLock()
	refresh := a.refreshToken
	a.mu.RUnlock()
	body := map[string]string{"grant_type": "refresh_token", "refresh_token": refresh}
	var resp refreshResponse
	url := "https://securetoken.googleapis.com/v1/token?key=" + a.cfg.APIKey
	if err := a.http.DoJSON(ctx, "POST", url, nil, body, &resp); err != nil {
		return "", fmt.Errorf("auth: refresh: %w", err)
	}
	secs, err := strconv.Atoi(resp.ExpiresIn)
	if err != nil {
		secs = 3600
	}
	a.mu.Lock()
	a.idToken = resp.IDToken
	a.refreshToken = resp.RefreshToken
	a.uid = resp.UserID
	a.expiresAt = time.Now().Add(time.Duration(secs) * time.Second)
	a.claims = decodeClaims(resp.IDToken)
	tok := a.idToken
	a.mu.Unlock()
	return tok, nil
}

// UID returns the Firebase user ID of the logged-in user, or "" if not logged in.
func (a *Auth) UID() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.uid
}

// Claims returns the JWT custom claims.
func (a *Auth) Claims() types.UserClaims {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.claims
}

// Logout clears local state. The JS SDK's signOut also revokes refresh tokens
// via Identity Toolkit — mirror that call.
func (a *Auth) Logout(ctx context.Context) error {
	a.mu.RLock()
	idToken := a.idToken
	a.mu.RUnlock()

	var err error
	if idToken != "" {
		_ = a.http.DoJSON(ctx, "POST", a.identityToolkitURL("update"), nil,
			map[string]string{"idToken": idToken}, nil)
	}
	a.mu.Lock()
	a.idToken, a.refreshToken, a.uid = "", "", ""
	a.expiresAt = time.Time{}
	a.claims = nil
	a.mu.Unlock()
	return err
}

// decodeClaims parses the JWT payload (no signature verification — the server
// already validated it when issuing the token, and the SDK treats it as an
// opaque bearer token).
func decodeClaims(jwt string) types.UserClaims {
	var claims types.UserClaims
	if jwt == "" {
		return claims
	}
	// Payload is the middle segment, base64url-encoded.
	var parts [3]string
	idx := 0
	start := 0
	for i := 0; i < len(jwt) && idx < 3; i++ {
		if jwt[i] == '.' {
			parts[idx] = jwt[start:i]
			idx++
			start = i + 1
		}
	}
	if idx < 2 {
		return claims
	}
	// We don't want to pull in encoding/base64 here for just this, but
	// it's necessary. Do it inline.
	payload, err := base64URLDecode(parts[1])
	if err != nil {
		return claims
	}
	_ = json.Unmarshal(payload, &claims)
	return claims
}
