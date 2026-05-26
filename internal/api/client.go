package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Client wraps HTTP calls to acme-api-gateway. Mirrors the shape of
// acme-sdk-js / acme-sdk-python so users get the same mental model.
type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

// New reads the API key from the credentials file written by `acme login`.
func New() (*Client, error) {
	key, err := loadStoredKey()
	if err != nil {
		return nil, fmt.Errorf("not logged in: run `acme login` first (%w)", err)
	}
	baseURL := os.Getenv("ACME_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.acmeworkflow.example/v1"
	}
	return &Client{
		BaseURL: baseURL,
		APIKey:  key,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) Request(method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(buf)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "acme-cli/1.2.0")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, body)
	}

	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func loadStoredKey() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(home + "/.acme/credentials")
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(data)), nil
}

func storeKey(key string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := home + "/.acme"
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(dir+"/credentials", []byte(key), 0600)
}

// StoreKey is the public hook for the `login` command to save the API key.
func StoreKey(key string) error {
	return storeKey(key)
}
