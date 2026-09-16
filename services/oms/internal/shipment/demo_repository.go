package shipment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrEventNotFound = errors.New("event not found")

func (r *Repository) ReplacePayload(ctx context.Context, shipmentID string, sequenceNo int, payload string) (string, error) {

	const query = `
		UPDATE oms.status_events e
		SET payload = $1
		FROM oms.status_events old
		WHERE e.id = old.id AND e.shipment_id = $2 AND e.sequence_no = $3
		RETURNING old.payload`

	var previous string
	err := r.db.QueryRowContext(ctx, query, payload, shipmentID, sequenceNo).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrEventNotFound
	}
	if err != nil {
		return "", fmt.Errorf("replace payload: %w", err)
	}
	return previous, nil
}
