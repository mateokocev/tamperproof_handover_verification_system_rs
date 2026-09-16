package order

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Material struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	Controlled bool   `json:"controlled"`
	Unit       string `json:"unit"`
}

type OrderItem struct {
	ID         string `json:"id"`
	OrderID    string `json:"order_id"`
	MaterialID string `json:"material_id"`
	Quantity   int    `json:"quantity"`
	BatchNo    string `json:"batch_no"`
}

type Order struct {
	ID               string      `json:"id"`
	OrderRef         string      `json:"order_ref"`
	OrdererPartyID   string      `json:"orderer_party_id"`
	ProviderPartyID  string      `json:"provider_party_id"`
	ProviderAddress  string      `json:"provider_address"`
	InitiatorAddress string      `json:"initiator_address"`
	Signature        string      `json:"signature"`
	PayloadHash      string      `json:"payload_hash"`
	Items            []OrderItem `json:"items"`
	CreatedAt        time.Time   `json:"created_at"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {

	return &Repository{db: db}
}

func nullIfEmpty(s string) sql.NullString {

	return sql.NullString{String: s, Valid: s != ""}
}

func decodeHex(s string) ([]byte, error) {

	return hex.DecodeString(strings.TrimPrefix(s, "0x"))
}

// Order methods
func (o Order) Validate() error {

	if o.OrderRef == "" {
		return errors.New("order_ref is required")
	}
	if o.OrdererPartyID == "" || o.ProviderPartyID == "" {
		return errors.New("orderer_party_id and provider_party_id are required")
	}
	if o.ProviderAddress == "" {
		return errors.New("provider_address is required (becomes the shipment's first custodian)")
	}
	if o.InitiatorAddress == "" || o.Signature == "" || o.PayloadHash == "" {
		return errors.New("initiator_address, signature and payload_hash are required")
	}
	if len(o.Items) == 0 {
		return errors.New("at least one item is required")
	}
	return nil
}

// Material methods
func (r *Repository) CreateMaterial(ctx context.Context, m Material) (Material, error) {

	if m.Unit == "" {
		m.Unit = "unit"
	}
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO webshop.materials (code, name, controlled, unit) VALUES ($1, $2, $3, $4) RETURNING id`,
		m.Code, m.Name, m.Controlled, m.Unit,
	).Scan(&m.ID)
	if err != nil {
		return Material{}, fmt.Errorf("create material: %w", err)
	}
	return m, nil
}

func (r *Repository) ListMaterials(ctx context.Context) ([]Material, error) {

	rows, err := r.db.QueryContext(ctx, `SELECT id, code, name, controlled, unit FROM webshop.materials ORDER BY code`)
	if err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	defer rows.Close()

	materials := []Material{}
	for rows.Next() {
		var m Material
		if err := rows.Scan(&m.ID, &m.Code, &m.Name, &m.Controlled, &m.Unit); err != nil {
			return nil, fmt.Errorf("scan material: %w", err)
		}
		materials = append(materials, m)
	}
	return materials, rows.Err()
}

// Order persistence methods
func (r *Repository) CreateOrder(ctx context.Context, o Order) (Order, error) {

	payloadHash, err := decodeHex(o.PayloadHash)
	if err != nil {
		return Order{}, fmt.Errorf("payload_hash: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO webshop.orders
			(order_ref, orderer_party_id, provider_party_id, initiator_address, signature, payload_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`,
		o.OrderRef, o.OrdererPartyID, o.ProviderPartyID, o.InitiatorAddress, o.Signature, payloadHash,
	).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("insert order: %w", err)
	}

	for i := range o.Items {
		item := &o.Items[i]
		item.OrderID = o.ID
		err = tx.QueryRowContext(ctx,
			`INSERT INTO webshop.order_items (order_id, material_id, quantity, batch_no) VALUES ($1, $2, $3, $4) RETURNING id`,
			item.OrderID, item.MaterialID, item.Quantity, nullIfEmpty(item.BatchNo),
		).Scan(&item.ID)
		if err != nil {
			return Order{}, fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Order{}, fmt.Errorf("commit: %w", err)
	}
	return o, nil
}

func (r *Repository) ListOrders(ctx context.Context) ([]Order, error) {

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_ref, orderer_party_id, provider_party_id, initiator_address, signature, created_at
		FROM webshop.orders
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.OrderRef, &o.OrdererPartyID, &o.ProviderPartyID,
			&o.InitiatorAddress, &o.Signature, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}
