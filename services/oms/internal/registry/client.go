package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var ErrNotFound = errors.New("party not found")

type Party struct {
	WalletAddress  string `json:"wallet_address"`
	RoleDescriptor string `json:"role_descriptor"`
	Status         string `json:"status"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {

	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) GetByAddress(ctx context.Context, address string) (Party, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/parties/"+address, nil)
	if err != nil {
		return Party{}, fmt.Errorf("registry request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return Party{}, fmt.Errorf("registry call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return Party{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return Party{}, fmt.Errorf("registry returned %d", resp.StatusCode)
	}

	var p Party
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return Party{}, fmt.Errorf("decode party: %w", err)
	}
	return p, nil
}
