package sms

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TwilioClient struct {
	accountSID string
	authToken  string
	from       string
	baseURL    string
	httpClient *http.Client
}

type TwilioOptions struct {
	AccountSID string
	AuthToken  string
	From       string
}

func NewTwilio(opt TwilioOptions) *TwilioClient {
	return &TwilioClient{
		accountSID: opt.AccountSID,
		authToken:  opt.AuthToken,
		from:       opt.From,
		baseURL:    "https://api.twilio.com",
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (t *TwilioClient) Send(ctx context.Context, to string, message string) (SendResult, error) {
	to = strings.TrimSpace(to)
	message = strings.TrimSpace(message)
	if to == "" || message == "" {
		return SendResult{Provider: "twilio"}, fmt.Errorf("to and message are required")
	}

	endpoint := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Messages.json", t.baseURL, t.accountSID)

	form := url.Values{}
	form.Set("To", to)
	form.Set("From", t.from)
	form.Set("Body", message)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return SendResult{Provider: "twilio"}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Basic auth: AccountSID:AuthToken
	basic := base64.StdEncoding.EncodeToString([]byte(t.accountSID + ":" + t.authToken))
	req.Header.Set("Authorization", "Basic "+basic)

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return SendResult{Provider: "twilio"}, err
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SendResult{Provider: "twilio"}, fmt.Errorf("twilio error %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	// Twilio จะคืน JSON มี field "sid" ฯลฯ :contentReference[oaicite:4]{index=4}
	var parsed struct {
		SID string `json:"sid"`
	}
	_ = json.Unmarshal(b, &parsed)

	return SendResult{
		Provider: "twilio",
		ID:       parsed.SID,
		Raw:      strings.TrimSpace(string(b)),
	}, nil
}
