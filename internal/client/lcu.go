package client

import (
	"context"
	"encoding/json"
	"fmt"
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

	//fmt.Println("Changed state")
	return nil
}
