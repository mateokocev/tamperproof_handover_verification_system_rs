package chain

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/auditlog"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

type Client struct {
	eth      *ethclient.Client
	contract *auditlog.AuditLog
	auth     *bind.TransactOpts
	mu       sync.Mutex
}

func NewClient(rpcURL, contractHex, privKeyHex string, chainID int64) (*Client, error) {

	eth, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial eth: %w", err)
	}

	key, err := crypto.HexToECDSA(strings.TrimPrefix(privKeyHex, "0x"))
	if err != nil {
		return nil, fmt.Errorf("parse chain key: %w", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(chainID))
	if err != nil {
		return nil, fmt.Errorf("transactor: %w", err)
	}

	contract, err := auditlog.NewAuditLog(common.HexToAddress(contractHex), eth)
	if err != nil {
		return nil, fmt.Errorf("bind contract: %w", err)
	}

	return &Client{eth: eth, contract: contract, auth: auth}, nil
}

func (c *Client) Close() {

	c.eth.Close()
}

func (c *Client) Lookup(ctx context.Context, eventHash [32]byte) (common.Address, uint64, bool, error) {

	r, err := c.contract.Get(&bind.CallOpts{Context: ctx}, eventHash)
	if err != nil {
		return common.Address{}, 0, false, fmt.Errorf("contract get: %w", err)
	}
	return r.Signer, r.BlockNumber, r.Exists, nil
}

func (c *Client) LookupHex(ctx context.Context, eventHashHex string) (string, int64, bool, error) {

	hash, err := event.DecodeHash(eventHashHex)
	if err != nil {
		return "", 0, false, fmt.Errorf("event hash: %w", err)
	}
	signer, block, exists, err := c.Lookup(ctx, hash)
	if err != nil {
		return "", 0, false, err
	}
	return signer.Hex(), int64(block), exists, nil
}

func (c *Client) Record(ctx context.Context, eventHash [32]byte, signer common.Address) (string, int64, error) {

	c.mu.Lock()
	defer c.mu.Unlock()

	opts := *c.auth
	opts.Context = ctx

	tx, err := c.contract.Record(&opts, eventHash, signer)
	if err != nil {
		return "", 0, fmt.Errorf("submit record: %w", err)
	}

	receipt, err := bind.WaitMined(ctx, c.eth, tx)
	if err != nil {
		return tx.Hash().Hex(), 0, fmt.Errorf("wait mined: %w", err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return tx.Hash().Hex(), receipt.BlockNumber.Int64(), fmt.Errorf("tx reverted")
	}
	return tx.Hash().Hex(), receipt.BlockNumber.Int64(), nil
}

func (c *Client) AnchorHex(ctx context.Context, eventHashHex, signerHex string) (string, int64, bool, error) {

	hash, err := event.DecodeHash(eventHashHex)
	if err != nil {
		return "", 0, false, fmt.Errorf("event hash: %w", err)
	}

	_, block, exists, err := c.Lookup(ctx, hash)
	if err != nil {
		return "", 0, false, err
	}
	if exists {
		return "", int64(block), true, nil
	}

	txHash, blk, err := c.Record(ctx, hash, common.HexToAddress(signerHex))
	if err != nil {
		return "", 0, false, err
	}
	return txHash, blk, false, nil
}
