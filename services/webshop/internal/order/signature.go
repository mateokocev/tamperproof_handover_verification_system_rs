package order

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

var ErrSignature = errors.New("order signature verification failed")

type orderPayloadItem struct {
	MaterialID string `json:"material_id"`
	Quantity   int    `json:"quantity"`
}

type orderPayload struct {
	OrderRef string             `json:"order_ref"`
	Items    []orderPayloadItem `json:"items"`
}

func (o Order) VerifySignature() error {

	items := make([]orderPayloadItem, len(o.Items))
	for i, it := range o.Items {
		items[i] = orderPayloadItem{MaterialID: it.MaterialID, Quantity: it.Quantity}
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(orderPayload{OrderRef: o.OrderRef, Items: items}); err != nil {
		return fmt.Errorf("%w: %v", ErrSignature, err)
	}
	body := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))

	claimed, err := decodeHex(o.PayloadHash)
	if err != nil {
		return fmt.Errorf("%w: payload_hash: %v", ErrSignature, err)
	}
	computed := event.PayloadHash(body)
	if !bytes.Equal(computed[:], claimed) {
		return fmt.Errorf("%w: payload_hash does not match the order contents", ErrSignature)
	}

	sig, err := decodeHex(o.Signature)
	if err != nil {
		return fmt.Errorf("%w: signature: %v", ErrSignature, err)
	}
	signer, err := event.RecoverMessage(claimed, sig)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSignature, err)
	}
	if !strings.EqualFold(signer.Hex(), o.InitiatorAddress) {
		return fmt.Errorf("%w: signed by %s, not by initiator %s", ErrSignature, signer.Hex(), o.InitiatorAddress)
	}
	return nil
}
