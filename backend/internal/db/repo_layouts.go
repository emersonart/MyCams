package db

import (
	"context"
	"encoding/json"
)

func (s *Store) ListLayoutsByUser(ctx context.Context, userID int64) ([]Layout, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, user_id, name, grid_config, created_at
		FROM layouts
		WHERE user_id = $1
		ORDER BY id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Layout
	for rows.Next() {
		var l Layout
		var raw []byte
		if err := rows.Scan(&l.ID, &l.UserID, &l.Name, &raw, &l.CreatedAt); err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &l.GridConfig)
		}
		if l.GridConfig == nil {
			l.GridConfig = map[string]any{}
		}
		list = append(list, l)
	}
	if list == nil {
		list = []Layout{}
	}
	return list, rows.Err()
}

func (s *Store) CreateLayout(ctx context.Context, userID int64, name string, gridConfig map[string]any) (*Layout, error) {
	if gridConfig == nil {
		gridConfig = map[string]any{}
	}
	raw, _ := json.Marshal(gridConfig)
	var l Layout
	var outRaw []byte
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO layouts (user_id, name, grid_config)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, name, grid_config, created_at
	`, userID, name, raw).Scan(&l.ID, &l.UserID, &l.Name, &outRaw, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(outRaw, &l.GridConfig)
	return &l, nil
}

func (s *Store) DeleteLayout(ctx context.Context, userID, layoutID int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM layouts WHERE id = $1 AND user_id = $2`, layoutID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
