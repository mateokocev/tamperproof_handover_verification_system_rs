package board

import (
	"strings"
	"sync"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

type Held struct {
	ShipmentID string `json:"shipment_id"`
	Holder     string `json:"holder"`
	Status     string `json:"status"`
	SequenceNo int    `json:"sequence_no"`
}

type Board struct {
	mu    sync.RWMutex
	state map[string]Held
}

func New() *Board {

	return &Board{state: map[string]Held{}}
}

func (b *Board) Apply(env event.Envelope) {

	b.mu.Lock()
	defer b.mu.Unlock()
	b.state[env.ShipmentID] = Held{
		ShipmentID: env.ShipmentID,
		Holder:     env.ToAddress,
		Status:     env.Status,
		SequenceNo: env.SequenceNo,
	}
}

func (b *Board) Snapshot() []Held {

	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Held, 0, len(b.state))
	for _, h := range b.state {
		out = append(out, h)
	}
	return out
}

func (b *Board) Holding(address string) []Held {

	b.mu.RLock()
	defer b.mu.RUnlock()
	out := []Held{}
	for _, h := range b.state {
		if strings.EqualFold(h.Holder, address) {
			out = append(out, h)
		}
	}
	return out
}
