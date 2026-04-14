package types

// Credentials is the union of login inputs accepted by the SDK.
// Exactly one of the embedded structs should be non-zero.
type Credentials struct {
	Email       string
	Password    string
	CustomToken string
	IDToken     string // OAuth ID token
	ProviderID  string // OAuth provider ID
	APIKey      string // Neurosity-issued API key
}

// Kind returns a short label describing which credential form is populated.
func (c Credentials) Kind() string {
	switch {
	case c.Email != "" && c.Password != "":
		return "emailPassword"
	case c.CustomToken != "":
		return "customToken"
	case c.IDToken != "" && c.ProviderID != "":
		return "oauth"
	case c.APIKey != "":
		return "apiKey"
	default:
		return ""
	}
}
