package firebaseauth

import (
	"context"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

type Admin struct {
	app *firebase.App
}

func NewAdmin(serviceAccountPath string) (*Admin, error) {
	if serviceAccountPath == "" {
		return nil, fmt.Errorf("FIREBASE_SERVICE_ACCOUNT_JSON is required")
	}
	app, err := firebase.NewApp(context.Background(), nil, option.WithCredentialsFile(serviceAccountPath))
	if err != nil {
		return nil, err
	}
	return &Admin{app: app}, nil
}

type VerifiedUser struct {
	UID         string
	PhoneNumber string
	Claims      map[string]any
}

func (a *Admin) VerifyIDToken(ctx context.Context, idToken string) (*VerifiedUser, error) {
	client, err := a.app.Auth(ctx)
	if err != nil {
		return nil, err
	}

	tok, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	// tok.UID คือ user id ใน Firebase
	// ถ้าต้องการ phone number ให้ดึง user record
	u, err := client.GetUser(ctx, tok.UID)
	if err != nil {
		return nil, err
	}

	return &VerifiedUser{
		UID:         tok.UID,
		PhoneNumber: u.PhoneNumber,
		Claims:      tok.Claims,
	}, nil
}
