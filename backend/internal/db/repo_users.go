package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("record not found")

const userSelectCols = `id, username, display_name, password_hash, role, totp_secret_enc, totp_enabled, created_at, updated_at`

func scanUser(row pgx.Row) (*User, error) {
	u := &User{}
	err := row.Scan(
		&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role,
		&u.TOTPSecretEnc, &u.TOTPEnabled, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Store) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (s *Store) CountAdmins(ctx context.Context) (int64, error) {
	var count int64
	err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count)
	return count, err
}

func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+userSelectCols+` FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *u)
	}
	if list == nil {
		list = []User{}
	}
	return list, rows.Err()
}

func (s *Store) CreateUser(ctx context.Context, username, displayName, passwordHash, role string) (*User, error) {
	row := s.Pool.QueryRow(ctx, `
		INSERT INTO users (username, display_name, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING `+userSelectCols,
		username, displayName, passwordHash, role,
	)
	return scanUser(row)
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	row := s.Pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE username = $1`, username)
	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (*User, error) {
	row := s.Pool.QueryRow(ctx, `SELECT `+userSelectCols+` FROM users WHERE id = $1`, id)
	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *Store) UpdateUserPassword(ctx context.Context, userID int64, passwordHash string) error {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1
	`, userID, passwordHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UpdateUserTOTP(ctx context.Context, userID int64, secretEnc string, enabled bool) error {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE users SET totp_secret_enc = $2, totp_enabled = $3, updated_at = NOW() WHERE id = $1
	`, userID, secretEnc, enabled)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListUserCameraPermissions(ctx context.Context, userID int64) ([]UserCameraPermission, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT camera_id, can_view, can_ptz
		FROM user_camera_permissions
		WHERE user_id = $1
		ORDER BY camera_id ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []UserCameraPermission
	for rows.Next() {
		var p UserCameraPermission
		if err := rows.Scan(&p.CameraID, &p.CanView, &p.CanPTZ); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	if perms == nil {
		perms = []UserCameraPermission{}
	}
	return perms, rows.Err()
}

func (s *Store) ReplaceUserCameraPermissions(ctx context.Context, userID int64, perms []UserCameraPermission) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_camera_permissions WHERE user_id = $1`, userID); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	for _, p := range perms {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_camera_permissions (user_id, camera_id, can_view, can_ptz)
			VALUES ($1, $2, $3, $4)
		`, userID, p.CameraID, p.CanView, p.CanPTZ); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
	}
	return tx.Commit(ctx)
}
