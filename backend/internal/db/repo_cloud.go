package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Store) ListCloudAccounts(ctx context.Context) ([]CloudAccount, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, provider, label, region, credentials_enc, status, created_at, updated_at
		FROM cloud_accounts
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []CloudAccount
	for rows.Next() {
		var a CloudAccount
		if err := rows.Scan(&a.ID, &a.Provider, &a.Label, &a.Region, &a.CredentialsEnc, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	if list == nil {
		list = []CloudAccount{}
	}
	return list, rows.Err()
}

func (s *Store) GetCloudAccountByID(ctx context.Context, id int64) (*CloudAccount, error) {
	var a CloudAccount
	err := s.Pool.QueryRow(ctx, `
		SELECT id, provider, label, region, credentials_enc, status, created_at, updated_at
		FROM cloud_accounts WHERE id = $1
	`, id).Scan(&a.ID, &a.Provider, &a.Label, &a.Region, &a.CredentialsEnc, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateCloudAccount(ctx context.Context, a CloudAccount) (*CloudAccount, error) {
	var out CloudAccount
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO cloud_accounts (provider, label, region, credentials_enc, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, provider, label, region, credentials_enc, status, created_at, updated_at
	`, a.Provider, a.Label, a.Region, a.CredentialsEnc, a.Status).Scan(
		&out.ID, &out.Provider, &out.Label, &out.Region, &out.CredentialsEnc, &out.Status, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) DeleteCloudAccount(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM cloud_accounts WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
