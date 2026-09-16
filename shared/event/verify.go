package event

import (
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type HandoverInput struct {
	OrderID          string
	SequenceNo       uint64
	PrevEventHashHex string
	Status           string
	FromHex          string
	ToHex            string
	WeightGrams      uint64
	Payload          []byte
	EmittedAt        int64
	SigToHex         string
	SigFromHex       string
}

// HandoverInput methods
func (in HandoverInput) event() (HandoverEvent, error) {

	prev, err := DecodeHash(in.PrevEventHashHex)
	if err != nil {
		return HandoverEvent{}, fmt.Errorf("prev_event_hash: %w", err)
	}

	return HandoverEvent{
		OrderID:       in.OrderID,
		SequenceNo:    in.SequenceNo,
		PrevEventHash: prev,
		Status:        in.Status,
		From:          common.HexToAddress(in.FromHex),
		To:            common.HexToAddress(in.ToHex),
		WeightGrams:   in.WeightGrams,
		PayloadHash:   PayloadHash(in.Payload),
		EmittedAt:     in.EmittedAt,
	}, nil
}

func (in HandoverInput) Digest(d Domain) ([]byte, error) {

	e, err := in.event()
	if err != nil {
		return nil, err
	}
	return e.Digest(d)
}

func (in HandoverInput) Verify(d Domain) ([]byte, error) {

	e, err := in.event()
	if err != nil {
		return nil, err
	}

	digest, err := e.Digest(d)
	if err != nil {
		return nil, err
	}

	if err := verifySig(digest, in.SigToHex, e.To); err != nil {
		return nil, fmt.Errorf("sig_to: %w", err)
	}

	if e.From != (common.Address{}) {
		if in.SigFromHex == "" {
			return nil, errors.New("sig_from: required when from is set")
		}
		if err := verifySig(digest, in.SigFromHex, e.From); err != nil {
			return nil, fmt.Errorf("sig_from: %w", err)
		}
	}

	return digest, nil
}

func verifySig(digest []byte, sigHex string, want common.Address) error {

	sig, err := hexutil.Decode(sigHex)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	got, err := Recover(digest, sig)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("recovered %s, expected %s", got.Hex(), want.Hex())
	}
	return nil
}
