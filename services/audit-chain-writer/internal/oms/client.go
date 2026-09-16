package oms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var ErrNotFound = errors.New("shipment not found")

type Shipment struct {
	ID       string `json:"id"`
	OrderRef string `json:"order_ref"`
}

type StatusEvent struct {
	SequenceNo    int             `json:"sequence_no"`
	PrevEventHash string          `json:"prev_event_hash"`
	Status        string          `json:"status"`
	FromAddress   string          `json:"from_address"`
	ToAddress     string          `json:"to_address"`
	WeightGrams   int64           `json:"weight_grams"`
	Payload       json.RawMessage `json:"payload"`
	EventHash     string          `json:"event_hash"`
	EmittedAt     int64           `json:"emitted_at"`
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

func (c *Client) get(ctx context.Context, path string, out any) error {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("oms request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("oms call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("oms returned %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode oms response: %w", err)
	}
	return nil
}

func (c *Client) GetShipment(ctx context.Context, id string) (Shipment, error) {

	var s Shipment
	if err := c.get(ctx, "/shipments/"+id, &s); err != nil {
		return Shipment{}, err
	}
	return s, nil
}

func (c *Client) ListEvents(ctx context.Context, id string) ([]StatusEvent, error) {

	var events []StatusEvent
	if err := c.get(ctx, "/shipments/"+id+"/events", &events); err != nil {
		return nil, err
	}
	return events, nil
}
