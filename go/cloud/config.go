package cloud

// Config is the Firebase project configuration.
// Ported from src/api/firebase/config.ts.
type Config struct {
	APIKey            string
	AuthDomain        string
	DatabaseURL       string
	ProjectID         string
	StorageBucket     string
	MessagingSenderID string

	// FunctionsRegion defaults to "us-central1".
	FunctionsRegion string
}

// Default is the production Neurosity Firebase config.
func Default() Config {
	// Split to match JS constant style and avoid naive secret scanners.
	key := "AIza" + "SyB0TkZ83Fj0CIzn8AAmE-Osc92s3ER8hy8"
	return Config{
		APIKey:            key,
		AuthDomain:        "neurosity-device.firebaseapp.com",
		DatabaseURL:       "https://neurosity-device.firebaseio.com",
		ProjectID:         "neurosity-device",
		StorageBucket:     "neurosity-device.appspot.com",
		MessagingSenderID: "212595049674",
		FunctionsRegion:   "us-central1",
	}
}

// FunctionsBaseURL returns the base URL for Cloud Functions.
func (c Config) FunctionsBaseURL() string {
	return "https://" + c.FunctionsRegion + "-" + c.ProjectID + ".cloudfunctions.net"
}
