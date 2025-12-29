package sms

import "context"

type Provider interface {
	Send(ctx context.Context, to string, message string) (SendResult, error)
}

type SendResult struct {
	Provider string `json:"provider"`
	ID       string `json:"id,omitempty"`
	Raw      string `json:"raw,omitempty"`
}
