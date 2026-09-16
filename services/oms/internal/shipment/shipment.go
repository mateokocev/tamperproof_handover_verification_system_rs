package shipment

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	StatusCreated   Status = "CREATED"
	StatusReceived  Status = "RECEIVED"
	StatusPrepared  Status = "PREPARED"
	StatusPickedUp  Status = "PICKED_UP"
	StatusInTransit Status = "IN_TRANSIT"
	StatusDelivered Status = "DELIVERED"
)

type Shipment struct {
	ID               string    `json:"id"`
	OrderRef         string    `json:"order_ref"`
	OrdererPartyID   string    `json:"orderer_party_id"`
	ProviderPartyID  string    `json:"provider_party_id"`
	CurrentStatus    Status    `json:"current_status"`
	CurrentCustodian string    `json:"current_custodian"`
	LastEventHash    string    `json:"last_event_hash"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type StatusEvent struct {
	ID            string          `json:"id"`
	ShipmentID    string          `json:"shipment_id"`
	SequenceNo    int             `json:"sequence_no"`
	PrevEventHash string          `json:"prev_event_hash"`
	Status        Status          `json:"status"`
	FromAddress   string          `json:"from_address"`
	ToAddress     string          `json:"to_address"`
	WeightGrams   int64           `json:"weight_grams"`
	Payload       json.RawMessage `json:"payload"`
	EventHash     string          `json:"event_hash"`
	SigTo         string          `json:"sig_to"`
	SigFrom       string          `json:"sig_from"`
	EmittedAt     int64           `json:"emitted_at"`
	CreatedAt     time.Time       `json:"created_at"`
}

type AppendEventRequest struct {
	Status        Status          `json:"status"`
	FromAddress   string          `json:"from_address"`
	ToAddress     string          `json:"to_address"`
	WeightGrams   int64           `json:"weight_grams"`
	SequenceNo    int             `json:"sequence_no"`
	PrevEventHash string          `json:"prev_event_hash"`
	Payload       json.RawMessage `json:"payload"`
	EmittedAt     int64           `json:"emitted_at"`
	SigTo         string          `json:"sig_to"`
	SigFrom       string          `json:"sig_from"`
}

// Status methods
func (s Status) Valid() bool {

	switch s {
	case StatusCreated, StatusReceived, StatusPrepared, StatusPickedUp, StatusInTransit, StatusDelivered:
		return true
	default:
		return false
	}
}

func (s Status) rank() int {

	switch s {
	case StatusCreated:
		return 0
	case StatusReceived:
		return 1
	case StatusPrepared:
		return 2
	case StatusPickedUp:
		return 3
	case StatusInTransit:
		return 4
	case StatusDelivered:
		return 5
	default:
		return -1
	}
}

func (s Status) CanFollow(current Status) bool {

	if current == StatusDelivered || s == StatusCreated {
		return false
	}
	return s.rank() >= current.rank()
}

func (s Status) ReceiverRole() string {

	switch s {
	case StatusPickedUp, StatusInTransit:
		return "COURIER"
	case StatusDelivered:
		return "ORDERING_BODY"
	default:
		return ""
	}
}

// Shipment methods
func (s Shipment) Validate() error {

	if s.OrderRef == "" {
		return errors.New("order_ref is required")
	}
	if s.OrdererPartyID == "" {
		return errors.New("orderer_party_id is required")
	}
	if s.ProviderPartyID == "" {
		return errors.New("provider_party_id is required")
	}
	if s.CurrentCustodian == "" {
		return errors.New("current_custodian is required")
	}
	return nil
}

// AppendEventRequest methods
func (r AppendEventRequest) Validate() error {

	if !r.Status.Valid() {
		return fmt.Errorf("invalid status: %q", r.Status)
	}
	if r.ToAddress == "" {
		return errors.New("to_address is required")
	}
	if r.WeightGrams < 0 {
		return errors.New("weight_grams cannot be negative")
	}
	if r.PrevEventHash == "" {
		return errors.New("prev_event_hash is required")
	}
	if r.SigTo == "" {
		return errors.New("sig_to is required")
	}
	if r.EmittedAt <= 0 {
		return errors.New("emitted_at is required")
	}
	return nil
}
