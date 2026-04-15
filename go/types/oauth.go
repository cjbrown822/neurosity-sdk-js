package types

// OAuthResponseType is "token" or "code".
type OAuthResponseType string

const (
	OAuthResponseToken OAuthResponseType = "token"
	OAuthResponseCode  OAuthResponseType = "code"
)

// OAuthConfig is the input to createOAuthURL.
type OAuthConfig struct {
	ClientID     string            `json:"clientId"`
	ClientSecret string            `json:"clientSecret,omitempty"`
	ResponseType OAuthResponseType `json:"responseType"`
	RedirectURI  string            `json:"redirectUri"`
	Scope        []string          `json:"scope"`
	State        string            `json:"state"`
}

// OAuthQuery is the input to getOAuthToken (server-side exchange).
type OAuthQuery struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	UserID       string `json:"userId"`
}

// OAuthQueryResult is the exchange reply.
type OAuthQueryResult struct {
	CustomToken string `json:"customToken"`
	UserID      string `json:"userId"`
}

// OAuthRemoveResponse is the reply from removeAccessOAuthApp.
type OAuthRemoveResponse struct {
	Ok bool `json:"ok"`
}
