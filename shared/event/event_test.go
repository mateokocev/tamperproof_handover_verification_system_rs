package event

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func testDomain() Domain {

	return Domain{
		Name:              "HandoverVerification",
		Version:           "1",
		ChainID:           31337,
		VerifyingContract: common.Address{},
	}
}

func sampleEvent(to common.Address) HandoverEvent {

	return HandoverEvent{
		OrderID:     "ORD-1",
		SequenceNo:  1,
		Status:      "PICKED_UP",
		From:        common.HexToAddress("0x1111111111111111111111111111111111111111"),
		To:          to,
		WeightGrams: 1000,
		PayloadHash: PayloadHash([]byte(`{}`)),
		EmittedAt:   1700000000,
	}
}

func TestSignRecoverRoundTrip(t *testing.T) {

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)

	e := sampleEvent(addr)
	digest, err := e.Digest(testDomain())
	if err != nil {
		t.Fatalf("digest: %v", err)
	}

	sig, err := Sign(digest, key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	got, err := Recover(digest, sig)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if got != addr {
		t.Fatalf("recovered %s, want %s", got.Hex(), addr.Hex())
	}
}

func TestDeterministicDigest(t *testing.T) {

	e := sampleEvent(common.HexToAddress("0x2222222222222222222222222222222222222222"))
	d1, err := e.Digest(testDomain())
	if err != nil {
		t.Fatalf("digest 1: %v", err)
	}
	d2, err := e.Digest(testDomain())
	if err != nil {
		t.Fatalf("digest 2: %v", err)
	}
	if !bytes.Equal(d1, d2) {
		t.Fatal("digest is not deterministic")
	}
}

func TestTamperBreaksSignature(t *testing.T) {

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)

	e := sampleEvent(addr)
	digest, err := e.Digest(testDomain())
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	sig, err := Sign(digest, key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	tampered := e
	tampered.WeightGrams = 950
	tamperedDigest, err := tampered.Digest(testDomain())
	if err != nil {
		t.Fatalf("tampered digest: %v", err)
	}

	if bytes.Equal(digest, tamperedDigest) {
		t.Fatal("tampering did not change the digest")
	}

	got, err := Recover(tamperedDigest, sig)
	if err == nil && got == addr {
		t.Fatal("old signature still validates against the tampered event")
	}
}
