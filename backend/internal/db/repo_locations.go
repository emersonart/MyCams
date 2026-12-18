package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Store) ListLocations(ctx context.Context) ([]Location, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, name, slug, type, notes, sort_order, created_at
		FROM locations
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Location
	for rows.Next() {
		var loc Location
		if err := rows.Scan(&loc.ID, &loc.Name, &loc.Slug, &loc.Type, &loc.Notes, &loc.SortOrder, &loc.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, loc)
	}
	if items == nil {
		items = []Location{}
	}
	return items, rows.Err()
}

func (s *Store) CreateLocation(ctx context.Context, loc Location) (*Location, error) {
	out := &Location{}
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO locations (name, slug, type, notes, sort_order)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, slug, type, notes, sort_order, created_at
	`, loc.Name, loc.Slug, loc.Type, loc.Notes, loc.SortOrder).Scan(
		&out.ID, &out.Name, &out.Slug, &out.Type, &out.Notes, &out.SortOrder, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateLocation(ctx context.Context, id int64, loc Location) (*Location, error) {
	out := &Location{}
	err := s.Pool.QueryRow(ctx, `
		UPDATE locations
		SET name = $2, slug = $3, type = $4, notes = $5, sort_order = $6
		WHERE id = $1
		RETURNING id, name, slug, type, notes, sort_order, created_at
	`, id, loc.Name, loc.Slug, loc.Type, loc.Notes, loc.SortOrder).Scan(
		&out.ID, &out.Name, &out.Slug, &out.Type, &out.Notes, &out.SortOrder, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) DeleteLocation(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM locations WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
