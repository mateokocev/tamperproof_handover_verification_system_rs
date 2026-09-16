package audit

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {

	return &Repository{db: db}
}

func nullIfEmpty(s string) sql.NullString {

	return sql.NullString{String: s, Valid: s != ""}
}

func (r *Repository) Ensure(ctx context.Context, env event.Envelope) (string, error) {

	hash, err := event.DecodeHash(env.EventHash)
	if err != nil {
		return "", fmt.Errorf("decode event hash: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO audit.audit_records (event_id, event_hash, from_address, to_address)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (event_hash) DO NOTHING`,
		env.EventID, hash[:], nullIfEmpty(env.FromAddress), env.ToAddress)
	if err != nil {
		return "", fmt.Errorf("ensure audit record: %w", err)
	}

	var status string
	if err := r.db.QueryRowContext(ctx,
		`SELECT status FROM audit.audit_records WHERE event_hash = $1`, hash[:],
	).Scan(&status); err != nil {
		return "", fmt.Errorf("read status: %w", err)
	}
	return status, nil
}

func (r *Repository) MarkConfirmed(ctx context.Context, eventHashHex, txHashHex string, block int64) error {

	hash, err := event.DecodeHash(eventHashHex)
	if err != nil {
		return err
	}

	var txBytes []byte
	if txHashHex != "" {
		tx, err := event.DecodeHash(txHashHex)
		if err != nil {
			return fmt.Errorf("decode tx hash: %w", err)
		}
		txBytes = tx[:]
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE audit.audit_records
		SET status = 'CONFIRMED', chain_tx_hash = $2, block_number = $3,
		    submitted_at = COALESCE(submitted_at, now()), confirmed_at = now()
		WHERE event_hash = $1`,
		hash[:], txBytes, block)
	if err != nil {
		return fmt.Errorf("mark confirmed: %w", err)
	}
	return nil
}

func (r *Repository) MarkFailed(ctx context.Context, eventHashHex, errMsg string) error {

	hash, err := event.DecodeHash(eventHashHex)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE audit.audit_records
		SET status = 'FAILED', last_error = $2, retry_count = retry_count + 1,
		    submitted_at = COALESCE(submitted_at, now())
		WHERE event_hash = $1`,
		hash[:], errMsg)
	if err != nil {
		return fmt.Errorf("mark failed: %w", err)
	}
	return nil
}
