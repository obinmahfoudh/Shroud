package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Define the regex for the port and password
var (
	portRegex     = regexp.MustCompile(`--app-port=([0-9]+)`)
	passwordRegex = regexp.MustCompile(`--remoting-auth-token=([\w-]+)`)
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

// Scans for running api and gets the port and password. Returns pointer to ClientInfo
// Got the process from this artciel, can refer to it here: https://hextechdocs.dev/getting-started-with-the-lcu-api/
func scanProcess(processName string) (*ClientInfo, error) {
	// Check running processes on Mac
	out, err := exec.Command("ps", "-A").Output()
	if err != nil {
		return nil, err
	}
	// Filters running processes for the process we want
	for _, line := range strings.Split(string(out), "\n") {
		// Check if string contains our process name
		if strings.Contains(line, processName) {
			portMatches := portRegex.FindStringSubmatch(line)
			passwordMatches := passwordRegex.FindStringSubmatch(line)
			// Since FindStringSubmatch returns an array of matches with index 0 being the overall match and index 1 being first submatch we make sure that the len of this slice is > 1.
			if len(portMatches) > 1 && len(passwordMatches) > 1 {
				log.Printf("Found process: %s Port: %s Password: %s", processName, portMatches[1], passwordMatches[1])
				return &ClientInfo{
					Port:     portMatches[1],
					Password: passwordMatches[1],
				}, nil
			}
		}
	}
	return nil, fmt.Errorf("%s not running", processName)
}

// Reused across all local API calls.
// Certificate is self-signed by riot so we ignore security checks.
var httpClient = &http.Client{
	Timeout: 6 * time.Second,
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
