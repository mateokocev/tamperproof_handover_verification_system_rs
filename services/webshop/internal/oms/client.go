package oms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ShipmentRequest struct {
	OrderRef         string `json:"order_ref"`
	OrdererPartyID   string `json:"orderer_party_id"`
	ProviderPartyID  string `json:"provider_party_id"`
	CurrentCustodian string `json:"current_custodian"`
}

type Shipment struct {
	ID            string `json:"id"`
	OrderRef      string `json:"order_ref"`
	CurrentStatus string `json:"current_status"`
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

func (c *Client) CreateShipment(ctx context.Context, req ShipmentRequest) (Shipment, error) {

	body, err := json.Marshal(req)
	if err != nil {
		return Shipment{}, fmt.Errorf("marshal shipment: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/shipments", bytes.NewReader(body))
	if err != nil {
		return Shipment{}, fmt.Errorf("oms request: %w", err)
	}
	httpReq.Header.Set("content-type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Shipment{}, fmt.Errorf("oms call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return Shipment{}, fmt.Errorf("oms create shipment returned %d", resp.StatusCode)
	}

	var s Shipment
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return Shipment{}, fmt.Errorf("decode shipment: %w", err)
	}
	return s, nil
}
