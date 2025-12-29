package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppPort     string
	SMSProvider string // twilio | fcm

	// Twilio
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioFrom       string

	// FCM
	FCMProjectID          string
	FCMServiceAccountJSON string

	//Firebase
	FirebaseServiceAccountJSON string
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:     getenv("APP_PORT", "8080"),
		SMSProvider: strings.ToLower(getenv("SMS_PROVIDER", "twilio")),

		TwilioAccountSID: strings.TrimSpace(os.Getenv("TWILIO_ACCOUNT_SID")),
		TwilioAuthToken:  strings.TrimSpace(os.Getenv("TWILIO_AUTH_TOKEN")),
		TwilioFrom:       strings.TrimSpace(os.Getenv("TWILIO_FROM")),

		FCMProjectID:          strings.TrimSpace(os.Getenv("FCM_PROJECT_ID")),
		FCMServiceAccountJSON: strings.TrimSpace(os.Getenv("FCM_SERVICE_ACCOUNT_JSON")),
		
		FirebaseServiceAccountJSON: strings.TrimSpace(os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON")),
	}

	if cfg.SMSProvider != "twilio" && cfg.SMSProvider != "fcm" {
		return cfg, fmt.Errorf("SMS_PROVIDER must be twilio or fcm")
	}

	if cfg.SMSProvider == "twilio" {
		if cfg.TwilioAccountSID == "" || cfg.TwilioAuthToken == "" || cfg.TwilioFrom == "" {
			return cfg, fmt.Errorf("missing Twilio config (TWILIO_ACCOUNT_SID/TWILIO_AUTH_TOKEN/TWILIO_FROM)")
		}
	}

	if cfg.SMSProvider == "fcm" {
		if cfg.FCMProjectID == "" || cfg.FCMServiceAccountJSON == "" {
			return cfg, fmt.Errorf("missing FCM config (FCM_PROJECT_ID/FCM_SERVICE_ACCOUNT_JSON)")
		}
	}

	return cfg, nil
}

func getenv(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}
