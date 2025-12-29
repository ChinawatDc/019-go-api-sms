package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/ChinawatDc/019-go-api-sms/internal/config"
	"github.com/ChinawatDc/019-go-api-sms/internal/firebaseauth"
	"github.com/ChinawatDc/019-go-api-sms/internal/httpserver"
	"github.com/ChinawatDc/019-go-api-sms/internal/sms"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// 1) SMS provider
	var provider sms.Provider
	switch cfg.SMSProvider {
	case "twilio":
		provider = sms.NewTwilio(sms.TwilioOptions{
			AccountSID: cfg.TwilioAccountSID,
			AuthToken:  cfg.TwilioAuthToken,
			From:       cfg.TwilioFrom,
		})
	case "fcm":
		provider = sms.NewFCM(sms.FCMOptions{
			ProjectID: cfg.FCMProjectID,
		})
	default:
		log.Fatalf("unknown SMS_PROVIDER: %s", cfg.SMSProvider)
	}

	// 2) Firebase admin (สำหรับ verify idToken)
	// แนะนำ: ถ้าไม่มี service account ก็ยังให้รันระบบ SMS ได้
	var fbHandlers *httpserver.FirebaseHandlers
	if cfg.FirebaseServiceAccountJSON != "" {
		fbAdmin, err := firebaseauth.NewAdmin(cfg.FirebaseServiceAccountJSON)
		if err != nil {
			log.Fatal(err)
		}
		fbHandlers = httpserver.NewFirebaseHandlers(fbAdmin)
	}

	// 3) HTTP server
	h := httpserver.NewHandlers(provider)
	r := httpserver.NewRouter(h, fbHandlers)

	log.Printf("server running :%s (provider=%s)", cfg.AppPort, cfg.SMSProvider)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
