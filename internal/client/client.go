package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ClientInfo gets the desired information to connect to the API.
type ClientInfo struct {
	Port     string
	Password string
}

type Client interface {
	Name() string
	GetStatus(ctx context.Context) (string, error)
	SetStatus(ctx context.Context, state string) error
}

// Reused across all local API calls.
// Certificate is self-signed by riot so we ignore security checks.
var httpClient = &http.Client{
	Timeout: 3 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
}

// Makes request to endpoint. We're really only making post requests so we're not expecting anythign in return.
// Used the process from: https://hextechdocs.dev/getting-started-with-the-lcu-api/
func makeHTTPReq(ctx context.Context, method, url, password string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	// Make expected authorization header "Basic + base64 encoded riot:password"
	auth := base64.StdEncoding.EncodeToString([]byte("riot:" + password))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Verify we succeeded
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned non-200 status code: %d %s", resp.StatusCode, resp.Status)
	}
	return respBody, nil
}
