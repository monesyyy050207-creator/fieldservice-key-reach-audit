package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://api.infrai.cc/v1"

type InfraiClient struct {
	key   string
	base  string
	http  *http.Client
	sleep func(time.Duration)
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("infrai request rejected (%d): %s", e.Status, e.Body)
}

func NewInfraiClient() (*InfraiClient, error) {
	key := strings.TrimSpace(os.Getenv("INFRAI_API_KEY"))
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	return &InfraiClient{key: key, base: baseURL, http: &http.Client{Timeout: 15 * time.Second}, sleep: time.Sleep}, nil
}

func (c *InfraiClient) do(ctx context.Context, method, path string, body any, out any) error {
	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	for attempt := 0; attempt < 4; attempt++ {
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env envelope
		if err := json.Unmarshal(data, &env); err != nil {
			return &APIError{Status: resp.StatusCode, Body: string(data)}
		}
		if !env.OK {
			return &APIError{Status: resp.StatusCode, Body: string(env.Error)}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			delay := time.Duration(1<<attempt) * 250 * time.Millisecond
			if value, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && value > 0 {
				delay = time.Duration(value) * time.Second
			}
			c.sleep(delay)
			continue
		}
		if resp.StatusCode >= 500 {
			return &APIError{Status: resp.StatusCode, Body: string(data)}
		}
		if out != nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return errors.New("retry budget exhausted")
}

type Key struct {
	KeyID     string    `json:"key_id"`
	Status    string    `json:"status"`
	Tier      string    `json:"tier"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Scopes    []string  `json:"scopes"`
}

func (c *InfraiClient) ListKeys(ctx context.Context) ([]Key, error) {
	var result struct {
		Items []Key `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/account/keys/list", nil, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (c *InfraiClient) RenderReview(ctx context.Context, markdown string) (json.RawMessage, error) {
	var result json.RawMessage
	err := c.do(ctx, http.MethodPost, "/pdf/generate", map[string]any{
		"markdown":    markdown,
		"page_size":   "A4",
		"orientation": "portrait",
		"store":       true,
	}, &result)
	return result, err
}

type WorkOrder struct {
	ID        string    `json:"id"`
	PhotoRefs []string  `json:"photo_refs"`
	Dispatch  string    `json:"dispatch_status"`
	FollowUp  string    `json:"technician_follow_up"`
	UpdatedAt time.Time `json:"updated_at"`
}

func CanReach(scopes []string, capability string) bool {
	for _, scope := range scopes {
		if scope == capability {
			return true
		}
	}
	return false
}

func VerifyWebhookSignature(body []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.TrimPrefix(signature, "sha256=")), []byte(expected))
}
