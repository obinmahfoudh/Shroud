package client

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// Define the regex for the port and password
var (
	portRegex     = regexp.MustCompile(`--app-port=([0-9]+)`)
	passwordRegex = regexp.MustCompile(`--remoting-auth-token=([\w-]+)`)
)

type LCUClient struct {
	info *ClientInfo
}

// DetectLCU scans running processes for LeagueClientUx
func DetectLCU() (*LCUClient, error) {
	info, err := scanProcess("LeagueClientUx")
	if err != nil {
		return nil, err
	}
	return &LCUClient{info: info}, nil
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
				fmt.Println(portMatches[1], passwordMatches[1])
				return &ClientInfo{
					Port:     portMatches[1],
					Password: passwordMatches[1],
				}, nil
			}
		}
	}
	return nil, fmt.Errorf("%s not running", processName)
}

func (c *LCUClient) Name() string {
	return "LCU"
}

func (c *LCUClient) GetStatus(ctx context.Context) (string, error) {
	// LCU API (/lol-chat/v1/me)
	url := fmt.Sprintf("https://127.0.0.1:%s/lol-chat/v1/me", c.info.Port)
	resp, err := makeHTTPReq(ctx, "GET", url, c.info.Password, nil)
	if err != nil {
		return "", err
	}

	var data struct {
		Availability string `json:"availability"`
	}
	if err := json.Unmarshal(resp, &data); err != nil {
		return "", err
	}
	return data.Availability, nil
}

// Changes the state using local API
func (c *LCUClient) SetStatus(ctx context.Context, state string) error {
	// LCU API (/lol-chat/v1/me)
	payload := map[string]string{"availability": state}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://127.0.0.1:%s/lol-chat/v1/me", c.info.Port)
	_, err = makeHTTPReq(ctx, "PUT", url, c.info.Password, body)
	if err != nil {
		return err
	}

	fmt.Println("Changed state")
	return nil
}
