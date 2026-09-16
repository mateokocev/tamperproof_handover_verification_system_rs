package verify

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/chain"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/oms"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

type EventVerdict struct {
	SequenceNo     int    `json:"sequence_no"`
	Status         string `json:"status"`
	StoredHash     string `json:"stored_hash"`
	RecomputedHash string `json:"recomputed_hash"`
	DBConsistent   bool   `json:"db_consistent"`
	OnChain        bool   `json:"on_chain"`
	OnChainSigner  string `json:"on_chain_signer,omitempty"`
	OnChainBlock   int64  `json:"on_chain_block,omitempty"`
	Verdict        string `json:"verdict"`
}

type Verifier struct {
	oms    *oms.Client
	chain  *chain.Client
	domain event.Domain
}

func NewVerifier(omsClient *oms.Client, chainClient *chain.Client, domain event.Domain) *Verifier {

	return &Verifier{oms: omsClient, chain: chainClient, domain: domain}
}

func (v *Verifier) VerifyShipment(ctx context.Context, shipmentID string) ([]EventVerdict, error) {

	ship, err := v.oms.GetShipment(ctx, shipmentID)
	if err != nil {
		return nil, err
	}

	events, err := v.oms.ListEvents(ctx, shipmentID)
	if err != nil {
		return nil, err
	}

	verdicts := make([]EventVerdict, 0, len(events))
	for _, e := range events {
		payload := e.Payload
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}

		input := event.HandoverInput{
			OrderID:          ship.OrderRef,
			SequenceNo:       uint64(e.SequenceNo),
			PrevEventHashHex: e.PrevEventHash,
			Status:           e.Status,
			FromHex:          e.FromAddress,
			ToHex:            e.ToAddress,
			WeightGrams:      uint64(e.WeightGrams),
			Payload:          payload,
			EmittedAt:        e.EmittedAt,
		}

		vd := EventVerdict{SequenceNo: e.SequenceNo, Status: e.Status, StoredHash: e.EventHash}

		digest, err := input.Digest(v.domain)
		if err != nil {
			vd.Verdict = "ERROR"
			verdicts = append(verdicts, vd)
			continue
		}

		vd.RecomputedHash = event.EncodeHash(digest)
		vd.DBConsistent = strings.EqualFold(vd.RecomputedHash, e.EventHash)

		signer, block, onChain, err := v.chain.LookupHex(ctx, vd.RecomputedHash)
		if err == nil && onChain {
			vd.OnChain = true
			vd.OnChainSigner = signer
			vd.OnChainBlock = block
		}

		switch {
		case vd.DBConsistent && vd.OnChain:
			vd.Verdict = "VERIFIED"
		case !vd.DBConsistent:
			vd.Verdict = "TAMPERED"
		default:
			vd.Verdict = "NOT_ANCHORED"
		}

		verdicts = append(verdicts, vd)
	}
	return verdicts, nil
}
