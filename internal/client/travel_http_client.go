package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type TravelHTTPClient struct {
	baseURL string
	http    *http.Client
}

func NewTravelHTTPClient(baseURL string, timeout time.Duration) *TravelHTTPClient {
	return &TravelHTTPClient{baseURL: baseURL, http: &http.Client{Timeout: timeout}}
}

func (c *TravelHTTPClient) CreateTravel(ctx context.Context, payload any) (map[string]any, error) {
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/travel", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("travel create failed: status=%d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *TravelHTTPClient) ConfirmTravel(ctx context.Context, routeID string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/travel/confirm/"+routeID, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("travel confirm failed: status=%d", resp.StatusCode)
	}
	return nil
}
