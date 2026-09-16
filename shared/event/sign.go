package event

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

func PayloadHash(payload []byte) [32]byte {

	return crypto.Keccak256Hash(payload)
}

func Sign(digest []byte, key *ecdsa.PrivateKey) ([]byte, error) {

	sig, err := crypto.Sign(digest, key)
	if err != nil {
		return nil, fmt.Errorf("sign: %w", err)
	}
	return sig, nil
}

func Recover(digest, sig []byte) (common.Address, error) {

	if len(sig) != 65 {
		return common.Address{}, fmt.Errorf("recover: signature must be 65 bytes, got %d", len(sig))
	}
	normalized := make([]byte, 65)
	copy(normalized, sig)
	if normalized[64] >= 27 {
		normalized[64] -= 27
	}
	pub, err := crypto.SigToPub(digest, normalized)
	if err != nil {
		return common.Address{}, fmt.Errorf("recover: %w", err)
	}
	return crypto.PubkeyToAddress(*pub), nil
}

func RecoverMessage(message, sig []byte) (common.Address, error) {

	prefix := fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))
	return Recover(crypto.Keccak256([]byte(prefix), message), sig)
}

func EncodeHash(b []byte) string {

	if len(b) == 0 {
		return ""
	}
	return hexutil.Encode(b)
}

func DecodeHash(s string) ([32]byte, error) {

	var h [32]byte
	b, err := hexutil.Decode(s)
	if err != nil {
		return h, fmt.Errorf("decode hash: %w", err)
	}
	if len(b) != 32 {
		return h, fmt.Errorf("expected 32-byte hash, got %d", len(b))
	}
	copy(h[:], b)
	return h, nil
}
