package shipment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

var (
	ErrNotFound          = errors.New("shipment not found")
	ErrChainConflict     = errors.New("event does not match current chain state")
	ErrSignature         = errors.New("signature verification failed")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type Repository struct {
	db     *sql.DB
	domain event.Domain
}

func NewRepository(db *sql.DB, domain event.Domain) *Repository {

	return &Repository{db: db, domain: domain}
}

func nullIfEmpty(s string) sql.NullString {

	return sql.NullString{String: s, Valid: s != ""}
}

func (r *Repository) CreateShipment(ctx context.Context, s Shipment) (Shipment, error) {

	const query = `
		INSERT INTO oms.shipments (order_ref, orderer_party_id, provider_party_id, current_custodian)
		VALUES ($1, $2, $3, $4)
		RETURNING id, current_status, last_event_hash, created_at, updated_at`

	var lastHash []byte
	err := r.db.QueryRowContext(ctx, query,
		s.OrderRef, s.OrdererPartyID, s.ProviderPartyID, s.CurrentCustodian,
	).Scan(&s.ID, &s.CurrentStatus, &lastHash, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return Shipment{}, fmt.Errorf("create shipment: %w", err)
	}
	s.LastEventHash = event.EncodeHash(lastHash)
	return s, nil
}

func (r *Repository) GetShipment(ctx context.Context, id string) (Shipment, error) {

	const query = `
		SELECT id, order_ref, orderer_party_id, provider_party_id,
		         current_status, current_custodian, last_event_hash, created_at, updated_at
		FROM oms.shipments
		WHERE id = $1`

	var s Shipment
	var lastHash []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID, &s.OrderRef, &s.OrdererPartyID, &s.ProviderPartyID,
		&s.CurrentStatus, &s.CurrentCustodian, &lastHash, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Shipment{}, ErrNotFound
	}
	if err != nil {
		return Shipment{}, fmt.Errorf("get shipment: %w", err)
	}
	s.LastEventHash = event.EncodeHash(lastHash)
	return s, nil
}

func (r *Repository) ListShipments(ctx context.Context) ([]Shipment, error) {

	const query = `
		SELECT id, order_ref, orderer_party_id, provider_party_id,
		         current_status, current_custodian, last_event_hash, created_at, updated_at
		FROM oms.shipments
		ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list shipments: %w", err)
	}
	defer rows.Close()

	shipments := []Shipment{}
	for rows.Next() {
		var s Shipment
		var lastHash []byte
		if err := rows.Scan(
			&s.ID, &s.OrderRef, &s.OrdererPartyID, &s.ProviderPartyID,
			&s.CurrentStatus, &s.CurrentCustodian, &lastHash, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan shipment: %w", err)
		}
		s.LastEventHash = event.EncodeHash(lastHash)
		shipments = append(shipments, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shipments: %w", err)
	}
	return shipments, nil
}

func (r *Repository) AppendEvent(ctx context.Context, shipmentID string, req AppendEventRequest) (StatusEvent, error) {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var orderRef string
	var currentStatus Status
	var lastHash []byte
	err = tx.QueryRowContext(ctx,
		`SELECT order_ref, current_status, last_event_hash FROM oms.shipments WHERE id = $1 FOR UPDATE`, shipmentID,
	).Scan(&orderRef, &currentStatus, &lastHash)
	if errors.Is(err, sql.ErrNoRows) {
		return StatusEvent{}, ErrNotFound
	}
	if err != nil {
		return StatusEvent{}, fmt.Errorf("load shipment: %w", err)
	}
	if !req.Status.CanFollow(currentStatus) {
		return StatusEvent{}, fmt.Errorf("%w: cannot go from %s to %s", ErrInvalidTransition, currentStatus, req.Status)
	}

	var nextSeq int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(sequence_no)+1, 0) FROM oms.status_events WHERE shipment_id = $1`, shipmentID,
	).Scan(&nextSeq); err != nil {
		return StatusEvent{}, fmt.Errorf("next sequence: %w", err)
	}

	var prev [32]byte
	if len(lastHash) == 32 {
		copy(prev[:], lastHash)
	}

	reqPrev, err := event.DecodeHash(req.PrevEventHash)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("%w: %v", ErrChainConflict, err)
	}
	if req.SequenceNo != nextSeq || reqPrev != prev {
		return StatusEvent{}, fmt.Errorf("%w: signed for sequence %d / prev %s, but chain is at %d / %s",
			ErrChainConflict, req.SequenceNo, req.PrevEventHash, nextSeq, event.EncodeHash(prev[:]))
	}

	payload := req.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}

	input := event.HandoverInput{
		OrderID:          orderRef,
		SequenceNo:       uint64(nextSeq),
		PrevEventHashHex: req.PrevEventHash,
		Status:           string(req.Status),
		FromHex:          req.FromAddress,
		ToHex:            req.ToAddress,
		WeightGrams:      uint64(req.WeightGrams),
		Payload:          payload,
		EmittedAt:        req.EmittedAt,
		SigToHex:         req.SigTo,
		SigFromHex:       req.SigFrom,
	}

	digest, err := input.Verify(r.domain)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("%w: %v", ErrSignature, err)
	}

	emittedAt := time.Unix(req.EmittedAt, 0).UTC()

	const insertEvent = `
		INSERT INTO oms.status_events
			(shipment_id, sequence_no, prev_event_hash, status, from_address, to_address,
			 weight_grams, payload, event_hash, sig_to, sig_from, emitted_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at`

	e := StatusEvent{
		ShipmentID:    shipmentID,
		SequenceNo:    nextSeq,
		PrevEventHash: event.EncodeHash(prev[:]),
		Status:        req.Status,
		FromAddress:   req.FromAddress,
		ToAddress:     req.ToAddress,
		WeightGrams:   req.WeightGrams,
		Payload:       payload,
		EventHash:     event.EncodeHash(digest),
		SigTo:         req.SigTo,
		SigFrom:       req.SigFrom,
		EmittedAt:     req.EmittedAt,
	}

	err = tx.QueryRowContext(ctx, insertEvent,
		shipmentID, nextSeq, prev[:], req.Status,
		nullIfEmpty(req.FromAddress), req.ToAddress, req.WeightGrams, string(payload),
		digest, req.SigTo, nullIfEmpty(req.SigFrom), emittedAt,
	).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("insert event: %w", err)
	}

	envelope, err := json.Marshal(event.Envelope{
		EventID:     e.ID,
		ShipmentID:  shipmentID,
		SequenceNo:  nextSeq,
		Status:      string(req.Status),
		FromAddress: req.FromAddress,
		ToAddress:   req.ToAddress,
		EventHash:   e.EventHash,
		SigTo:       req.SigTo,
		SigFrom:     req.SigFrom,
		EmittedAt:   req.EmittedAt,
	})
	if err != nil {
		return StatusEvent{}, fmt.Errorf("marshal envelope: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO oms.event_outbox (event_id, topic, payload) VALUES ($1, $2, $3)`,
		e.ID, bus.Subject, envelope)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("insert outbox: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE oms.shipments
		SET current_status = $1, current_custodian = $2, last_event_hash = $3, updated_at = now()
		WHERE id = $4`,
		req.Status, req.ToAddress, digest, shipmentID)
	if err != nil {
		return StatusEvent{}, fmt.Errorf("update shipment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return StatusEvent{}, fmt.Errorf("commit: %w", err)
	}
	return e, nil
}

func (r *Repository) ListEvents(ctx context.Context, shipmentID string) ([]StatusEvent, error) {

	const query = `
		SELECT id, shipment_id, sequence_no, prev_event_hash, status, from_address, to_address,
				 weight_grams, payload, event_hash, sig_to, sig_from, emitted_at, created_at
		FROM oms.status_events
		WHERE shipment_id = $1
		ORDER BY sequence_no`

	rows, err := r.db.QueryContext(ctx, query, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	events := []StatusEvent{}
	for rows.Next() {
		var e StatusEvent
		var fromAddr, sigFrom sql.NullString
		var prevHash, eventHash []byte
		var payloadStr string
		var emittedAt time.Time
		if err := rows.Scan(
			&e.ID, &e.ShipmentID, &e.SequenceNo, &prevHash, &e.Status,
			&fromAddr, &e.ToAddress, &e.WeightGrams, &payloadStr, &eventHash,
			&e.SigTo, &sigFrom, &emittedAt, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.FromAddress = fromAddr.String
		e.SigFrom = sigFrom.String
		e.Payload = json.RawMessage(payloadStr)
		e.PrevEventHash = event.EncodeHash(prevHash)
		e.EventHash = event.EncodeHash(eventHash)
		e.EmittedAt = emittedAt.Unix()
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}
	return events, nil
}
