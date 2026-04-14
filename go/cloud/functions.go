package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cjbrown822/neurosity-sdk-go/internal/httpx"
	"github.com/cjbrown822/neurosity-sdk-go/types"
)

// Functions is a Firebase Cloud Functions callable client that mirrors the JS
// SDK's httpsCallable. It POSTs {"data": body} to
//
//	<functionsBaseURL>/<name>
//
// and unwraps the {"result": ...} envelope on success.
type Functions struct {
	cfg  Config
	auth *Auth
	http *httpx.Client
}

// NewFunctions builds a callable client.
func NewFunctions(cfg Config, auth *Auth, hc *httpx.Client) *Functions {
	return &Functions{cfg: cfg, auth: auth, http: hc}
}

// Call invokes the given function by name. body is the raw input that becomes
// the data field; out receives the unwrapped result (may be nil).
func (f *Functions) Call(ctx context.Context, name string, body, out any) error {
	tok, err := f.auth.IDToken(ctx)
	if err != nil {
		return err
	}
	url := f.cfg.FunctionsBaseURL() + "/" + name
	envelope := map[string]any{"data": body}
	var wrapped struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}
	headers := map[string]string{"Authorization": "Bearer " + tok}
	if err := f.http.DoJSON(ctx, "POST", url, headers, envelope, &wrapped); err != nil {
		return fmt.Errorf("callable %s: %w", name, err)
	}
	if wrapped.Error != nil {
		return fmt.Errorf("callable %s: %s", name, wrapped.Error.Message)
	}
	if out == nil || len(wrapped.Result) == 0 {
		return nil
	}
	return json.Unmarshal(wrapped.Result, out)
}

// CreateCustomToken invokes the createCustomToken cloud function.
func (f *Functions) CreateCustomToken(ctx context.Context) (string, error) {
	var out struct {
		CustomToken string `json:"customToken"`
	}
	// JS ships no input; pass nil so envelope becomes {"data":null}.
	if err := f.Call(ctx, "createCustomToken", nil, &out); err != nil {
		return "", err
	}
	if out.CustomToken == "" {
		return "", errors.New("createCustomToken: empty token")
	}
	return out.CustomToken, nil
}

// CreateBluetoothToken issues a short-lived BLE auth token.
func (f *Functions) CreateBluetoothToken(ctx context.Context, deviceID string) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	if err := f.Call(ctx, "createBluetoothToken", map[string]string{"deviceId": deviceID}, &out); err != nil {
		return "", err
	}
	return out.Token, nil
}

// CreateAPIKey creates a Neurosity API key.
func (f *Functions) CreateAPIKey(ctx context.Context, req types.CreateApiKeyRequest) (types.ApiKeyRecord, error) {
	var out types.ApiKeyRecord
	err := f.Call(ctx, "createApiKey", req, &out)
	return out, err
}

// RemoveAPIKey deletes an API key by its ID.
func (f *Functions) RemoveAPIKey(ctx context.Context, apiKeyID string) (types.RemoveApiKeyResponse, error) {
	var out types.RemoveApiKeyResponse
	err := f.Call(ctx, "removeApiKey", map[string]string{"apiKeyId": apiKeyID}, &out)
	return out, err
}
