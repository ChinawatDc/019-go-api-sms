package sms

import (
	"context"
	"fmt"
)

type FCMClient struct {
	projectID string
}

type FCMOptions struct {
	ProjectID string
	// ServiceAccountJSONPath string  // ต่อเพิ่มได้
}

func NewFCM(opt FCMOptions) *FCMClient {
	return &FCMClient{projectID: opt.ProjectID}
}

// NOTE: FCM ไม่ใช่ SMS — ต้องมี device token/topic ของแอปปลายทาง
func (f *FCMClient) Send(ctx context.Context, to string, message string) (SendResult, error) {
	return SendResult{Provider: "fcm"}, fmt.Errorf("FCM is push notification, not SMS. Provide device token/topic implementation.")
}
