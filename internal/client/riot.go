package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

type RiotClient struct {
	info *ClientInfo
}

// DetectRiot scans running processes for the Riot Client.
func DetectRiot() (*RiotClient, error) {
	info, err := scanProcess("Riot Client")
	if err != nil {
		return nil, err
	}
	return &RiotClient{info: info}, nil
}

func (c *RiotClient) Name() string {
	return "Riot"
}

func (c *RiotClient) GetStatus(ctx context.Context) (string, error) {
	url := fmt.Sprintf("https://127.0.0.1:%s/social/v1/presences/session", c.info.Port)
	resp, err := makeHTTPReq(ctx, "GET", url, c.info.Password, nil)
	if err != nil {
		return "", err
	}
	//log.Printf("[Riot] raw session JSON: %s\n", string(resp))

	var data struct {
		Player struct {
			Show string `json:"show"`
		} `json:"player"`
	}
	if err := json.Unmarshal(resp, &data); err != nil {
		return "", err
	}

	return showToState(data.Player.Show), nil
}

func (c *RiotClient) SetStatus(ctx context.Context, state string) error {
	payload := map[string]any{
		"player": map[string]string{
			"show": stateToShow(state),
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://127.0.0.1:%s/social/v1/presences/session", c.info.Port)
	_, err = makeHTTPReq(ctx, "PUT", url, c.info.Password, body)
	if err != nil {
		return err
	}

	log.Println("Changed Riot state")
	return nil
}

// ClearProductPresence removes a specific product's chat presence entry
// (e.g. "league_of_legends") so it doesn't override the Riot Client status.
func (c *RiotClient) ClearProductPresence(ctx context.Context, product string) error {
	payload := map[string]string{"product": product}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://127.0.0.1:%s/chat/v3/me", c.info.Port)
	_, err = makeHTTPReq(ctx, "DELETE", url, c.info.Password, body)
	if err != nil {
		return err
	}
	return nil
}

func showToState(show string) string {
	switch strings.ToLower(show) {
	case "available":
		return "chat"
	case "unavailable":
		return "offline"
	case "mobile":
		return "mobile"
	default:
		return strings.ToLower(show)
	}
}

func stateToShow(state string) string {
	switch strings.ToLower(state) {
	case "chat":
		return "AVAILABLE"
	case "offline":
		return "UNAVAILABLE"
	case "mobile":
		return "MOBILE"
	default:
		return strings.ToUpper(state)
	}
}
