package outbox

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
)

type Relay struct {
	db       *sql.DB
	bus      *bus.Bus
	interval time.Duration
}

func NewRelay(db *sql.DB, b *bus.Bus, interval time.Duration) *Relay {

	return &Relay{db: db, bus: b, interval: interval}
}

func (r *Relay) Run(ctx context.Context) {

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.drain(ctx); err != nil {
				log.Printf("outbox relay: %v", err)
			}
		}
	}
}

func (r *Relay) drain(ctx context.Context) error {

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, payload FROM oms.event_outbox WHERE published_at IS NULL ORDER BY created_at LIMIT 100`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type pending struct {
		id      int64
		payload []byte
	}
	var batch []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.payload); err != nil {
			return err
		}
		batch = append(batch, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, p := range batch {
		if _, err := r.bus.Publish(ctx, p.payload); err != nil {
			return err
		}
		if _, err := r.db.ExecContext(ctx,
			`UPDATE oms.event_outbox SET published_at = now() WHERE id = $1`, p.id); err != nil {
			return err
		}
	}
	return nil
}
