package types

import "time"

// ApiKeyScopes is a set of boolean capability flags.
type ApiKeyScopes map[string]bool

// ApiKeyRecord is what the server returns for a created API key.
type ApiKeyRecord struct {
	ID          string       `json:"id"`
	APIKey      string       `json:"apiKey"`
	Description string       `json:"description"`
	UserID      string       `json:"userId"`
	Scopes      ApiKeyScopes `json:"scopes"`
	CreatedAt   time.Time    `json:"createdAt"`
	ExpiresOn   *time.Time   `json:"expiresOn"`
}

// CreateApiKeyRequest is the payload for createApiKey.
type CreateApiKeyRequest struct {
	Description string       `json:"description"`
	Scopes      ApiKeyScopes `json:"scopes"`
	ExpiresOn   *time.Time   `json:"expiresOn,omitempty"`
}

// RemoveApiKeyResponse is the reply from removeApiKey.
type RemoveApiKeyResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// CreateCustomTokenForAPIKeyResponse is the reply we exchange for a Firebase
// sign-in when the user authenticates via API key.
type CreateCustomTokenForAPIKeyResponse struct {
	CustomToken string       `json:"customToken"`
	UserID      string       `json:"userId"`
	Scopes      ApiKeyScopes `json:"scopes"`
	APIKeyID    string       `json:"apiKeyId"`
}
