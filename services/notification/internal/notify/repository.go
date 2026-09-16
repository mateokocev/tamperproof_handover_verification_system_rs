package notify

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

type Recipient struct {
	ID      string `json:"id"`
	Address string `json:"address"`
	Channel string `json:"channel"`
	Target  string `json:"target"`
}

type Notification struct {
	ID          string     `json:"id"`
	EventID     string     `json:"event_id"`
	RecipientID string     `json:"recipient_id"`
	Channel     string     `json:"channel"`
	Status      string     `json:"status"`
	SentAt      *time.Time `json:"sent_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {

	return &Repository{db: db}
}

// Recipient methods
func (r Recipient) Validate() error {

	if r.Address == "" {
		return errors.New("address is required")
	}
	if r.Channel != "EMAIL" && r.Channel != "SMS" {
		return errors.New("channel must be EMAIL or SMS")
	}
	if r.Target == "" {
		return errors.New("target is required")
	}
	return nil
}

func (r *Repository) CreateRecipient(ctx context.Context, rec Recipient) (Recipient, error) {

	err := r.db.QueryRowContext(ctx,
		`INSERT INTO notify.recipients (address, channel, target) VALUES ($1, $2, $3) RETURNING id`,
		rec.Address, rec.Channel, rec.Target,
	).Scan(&rec.ID)
	if err != nil {
		return Recipient{}, fmt.Errorf("create recipient: %w", err)
	}
	return rec, nil
}

func (r *Repository) ListRecipients(ctx context.Context) ([]Recipient, error) {

	rows, err := r.db.QueryContext(ctx, `SELECT id, address, channel, target FROM notify.recipients ORDER BY address`)
	if err != nil {
		return nil, fmt.Errorf("list recipients: %w", err)
	}
	defer rows.Close()

	recipients := []Recipient{}
	for rows.Next() {
		var rec Recipient
		if err := rows.Scan(&rec.ID, &rec.Address, &rec.Channel, &rec.Target); err != nil {
			return nil, fmt.Errorf("scan recipient: %w", err)
		}
		recipients = append(recipients, rec)
	}
	return recipients, rows.Err()
}

// Notification methods
func (r *Repository) NotifyForEvent(ctx context.Context, eventID string, addresses []string) (int, error) {

	const query = `
		INSERT INTO notify.notifications (event_id, recipient_id, channel, status, sent_at)
		SELECT $1, rc.id, rc.channel, 'SENT', now()
		FROM notify.recipients rc
		WHERE rc.address = ANY($2)
		ON CONFLICT (event_id, recipient_id) DO NOTHING`

	res, err := r.db.ExecContext(ctx, query, eventID, pq.Array(addresses))
	if err != nil {
		return 0, fmt.Errorf("notify for event: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (r *Repository) ListNotifications(ctx context.Context) ([]Notification, error) {

	const query = `
		SELECT id, event_id, recipient_id, channel, status, sent_at, created_at
		FROM notify.notifications
		ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	notifications := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.EventID, &n.RecipientID, &n.Channel, &n.Status, &n.SentAt, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}
