package party

import (
	"context"      // koristimo za poništavanje querya
	"database/sql" // db paket
	"errors"
	"fmt" // formatting
)

var ErrNotFound = errors.New("party not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {

	return &Repository{db: db}
}

// CRUD
func (r *Repository) Create(ctx context.Context, p Party) (Party, error) {

	const query = `
		INSERT INTO registry.parties (legal_name, license_no, wallet_address, role_descriptor)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, registered_at`

	err := r.db.QueryRowContext(ctx, query,
		p.LegalName, p.LicenseNo, p.WalletAddress, p.RoleDescriptor,
	).Scan(&p.ID, &p.Status, &p.RegisteredAt)
	if err != nil {
		return Party{}, fmt.Errorf("create party: %w", err)
	}
	return p, nil
}

func (r *Repository) List(ctx context.Context) ([]Party, error) {

	const query = `
		SELECT id, legal_name, license_no, wallet_address, role_descriptor, status, registered_at
		FROM registry.parties
		ORDER BY registered_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list parties: %w", err)
	}
	defer rows.Close()

	parties := []Party{}
	for rows.Next() {
		var p Party
		if err := rows.Scan(
			&p.ID, &p.LegalName, &p.LicenseNo, &p.WalletAddress,
			&p.RoleDescriptor, &p.Status, &p.RegisteredAt,
		); err != nil {
			return nil, fmt.Errorf("scan party: %w", err)
		}
		parties = append(parties, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parties: %w", err)
	}
	return parties, nil
}

func (r *Repository) GetByAddress(ctx context.Context, walletAddress string) (Party, error) {

	const query = `
		SELECT id, legal_name, license_no, wallet_address, role_descriptor, status, registered_at
		FROM registry.parties
		WHERE wallet_address = $1`

	var p Party
	err := r.db.QueryRowContext(ctx, query, walletAddress).Scan(
		&p.ID, &p.LegalName, &p.LicenseNo, &p.WalletAddress,
		&p.RoleDescriptor, &p.Status, &p.RegisteredAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Party{}, ErrNotFound
	}
	if err != nil {
		return Party{}, fmt.Errorf("get party by address: %w", err)
	}
	return p, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, walletAddress string, status Status) (Party, error) {

	const query = `
		UPDATE registry.parties
		SET status = $1
		WHERE wallet_address = $2
		RETURNING id, legal_name, license_no, wallet_address, role_descriptor, status, registered_at`

	var p Party
	err := r.db.QueryRowContext(ctx, query, status, walletAddress).Scan(
		&p.ID, &p.LegalName, &p.LicenseNo, &p.WalletAddress,
		&p.RoleDescriptor, &p.Status, &p.RegisteredAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Party{}, ErrNotFound
	}
	if err != nil {
		return Party{}, fmt.Errorf("update party status: %w", err)
	}
	return p, nil
}
