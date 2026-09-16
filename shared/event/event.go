package event

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

type Domain struct {
	Name              string
	Version           string
	ChainID           int64
	VerifyingContract common.Address
}

func NewDomain(name, version string, chainID int64, verifyingContractHex string) Domain {

	return Domain{
		Name:              name,
		Version:           version,
		ChainID:           chainID,
		VerifyingContract: common.HexToAddress(verifyingContractHex),
	}
}

type HandoverEvent struct {
	OrderID       string
	SequenceNo    uint64
	PrevEventHash [32]byte
	Status        string
	From          common.Address
	To            common.Address
	WeightGrams   uint64
	PayloadHash   [32]byte
	EmittedAt     int64
}

// HandoverEvent methods
func (e HandoverEvent) Digest(d Domain) ([]byte, error) {

	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"HandoverEvent": {
				{Name: "orderId", Type: "string"},
				{Name: "sequenceNo", Type: "uint256"},
				{Name: "prevEventHash", Type: "bytes32"},
				{Name: "status", Type: "string"},
				{Name: "from", Type: "address"},
				{Name: "to", Type: "address"},
				{Name: "weightGrams", Type: "uint256"},
				{Name: "payloadHash", Type: "bytes32"},
				{Name: "emittedAt", Type: "uint256"},
			},
		},
		PrimaryType: "HandoverEvent",
		Domain: apitypes.TypedDataDomain{
			Name:              d.Name,
			Version:           d.Version,
			ChainId:           math.NewHexOrDecimal256(d.ChainID),
			VerifyingContract: d.VerifyingContract.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"orderId":       e.OrderID,
			"sequenceNo":    math.NewHexOrDecimal256(int64(e.SequenceNo)),
			"prevEventHash": hexutil.Encode(e.PrevEventHash[:]),
			"status":        e.Status,
			"from":          e.From.Hex(),
			"to":            e.To.Hex(),
			"weightGrams":   math.NewHexOrDecimal256(int64(e.WeightGrams)),
			"payloadHash":   hexutil.Encode(e.PayloadHash[:]),
			"emittedAt":     math.NewHexOrDecimal256(e.EmittedAt),
		},
	}

	digest, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, fmt.Errorf("eip712 digest: %w", err)
	}
	return digest, nil
}
