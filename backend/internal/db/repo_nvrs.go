package db

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const nvrSelectCols = `
	n.id, n.location_id, COALESCE(l.name, '') AS location_name,
	n.name, n.slug, n.brand, n.protocol,
	n.host, n.port, n.control_port, n.username, n.password_enc,
	n.channel_count,
	(SELECT COUNT(*) FROM cameras c WHERE c.nvr_id = n.id) AS camera_count,
	n.device_info, n.status, n.last_seen_at, n.enabled,
	n.created_at, n.updated_at
`

func scanNVR(row pgx.Row) (*NVR, error) {
	var nvr NVR
	var infoBytes []byte
	err := row.Scan(
		&nvr.ID, &nvr.LocationID, &nvr.LocationName,
		&nvr.Name, &nvr.Slug, &nvr.Brand, &nvr.Protocol,
		&nvr.Host, &nvr.Port, &nvr.ControlPort, &nvr.Username, &nvr.PasswordEnc,
		&nvr.ChannelCount, &nvr.CameraCount,
		&infoBytes, &nvr.Status, &nvr.LastSeenAt, &nvr.Enabled,
		&nvr.CreatedAt, &nvr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	nvr.HasPassword = nvr.PasswordEnc != ""
	if len(infoBytes) > 0 {
		_ = json.Unmarshal(infoBytes, &nvr.DeviceInfo)
	}
	if nvr.DeviceInfo == nil {
		nvr.DeviceInfo = map[string]any{}
	}
	return &nvr, nil
}

func (s *Store) queryNVRs(ctx context.Context, sql string, args ...any) ([]NVR, error) {
	rows, err := s.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []NVR
	for rows.Next() {
		nvr, err := scanNVR(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *nvr)
	}
	if list == nil {
		list = []NVR{}
	}
	return list, rows.Err()
}

func (s *Store) ListNVRs(ctx context.Context) ([]NVR, error) {
	return s.queryNVRs(ctx, `
		SELECT `+nvrSelectCols+`
		FROM nvrs n
		LEFT JOIN locations l ON l.id = n.location_id
		ORDER BY n.id ASC
	`)
}

func (s *Store) ListEnabledNVRs(ctx context.Context) ([]NVR, error) {
	return s.queryNVRs(ctx, `
		SELECT `+nvrSelectCols+`
		FROM nvrs n
		LEFT JOIN locations l ON l.id = n.location_id
		WHERE n.enabled = TRUE
		ORDER BY n.id ASC
	`)
}

func (s *Store) GetNVRByID(ctx context.Context, id int64) (*NVR, error) {
	row := s.Pool.QueryRow(ctx, `
		SELECT `+nvrSelectCols+`
		FROM nvrs n
		LEFT JOIN locations l ON l.id = n.location_id
		WHERE n.id = $1
	`, id)
	nvr, err := scanNVR(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return nvr, err
}

func (s *Store) CreateNVR(ctx context.Context, nvr NVR) (*NVR, error) {
	infoJSON, _ := json.Marshal(nvr.DeviceInfo)
	if infoJSON == nil {
		infoJSON = []byte("{}")
	}
	var id int64
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO nvrs (
			location_id, name, slug, brand, protocol,
			host, port, control_port, username, password_enc,
			channel_count, device_info, status, enabled
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id
	`,
		nvr.LocationID, nvr.Name, nvr.Slug, nvr.Brand, nvr.Protocol,
		nvr.Host, nvr.Port, nvr.ControlPort, nvr.Username, nvr.PasswordEnc,
		nvr.ChannelCount, infoJSON, nvr.Status, nvr.Enabled,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetNVRByID(ctx, id)
}

func (s *Store) UpdateNVR(ctx context.Context, id int64, nvr NVR) (*NVR, error) {
	tag, err := s.Pool.Exec(ctx, `
		UPDATE nvrs SET
			location_id = $2,
			name = $3,
			slug = $4,
			brand = $5,
			protocol = $6,
			host = $7,
			port = $8,
			control_port = $9,
			username = $10,
			password_enc = $11,
			channel_count = $12,
			enabled = $13,
			updated_at = NOW()
		WHERE id = $1
	`,
		id, nvr.LocationID, nvr.Name, nvr.Slug, nvr.Brand, nvr.Protocol,
		nvr.Host, nvr.Port, nvr.ControlPort, nvr.Username, nvr.PasswordEnc,
		nvr.ChannelCount, nvr.Enabled,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetNVRByID(ctx, id)
}

func (s *Store) UpdateNVRStatusAndInfo(ctx context.Context, id int64, status string, channelCount int, info map[string]any, seenAt *time.Time) error {
	var infoJSON []byte
	if info != nil {
		infoJSON, _ = json.Marshal(info)
	}
	_, err := s.Pool.Exec(ctx, `
		UPDATE nvrs
		SET status = $2,
			channel_count = CASE WHEN $3 > 0 THEN $3 ELSE channel_count END,
			device_info = CASE WHEN $4::jsonb IS NOT NULL THEN $4::jsonb ELSE device_info END,
			last_seen_at = COALESCE($5, last_seen_at),
			updated_at = NOW()
		WHERE id = $1
	`, id, status, channelCount, infoJSON, seenAt)
	return err
}

func (s *Store) PropagateNVRConnectionToCameras(ctx context.Context, nvr NVR) error {
	_, err := s.Pool.Exec(ctx, `
		UPDATE cameras
		SET location_id = $2,
			host = $3,
			port = $4,
			control_port = $5,
			username = $6,
			password_enc = $7,
			updated_at = NOW()
		WHERE nvr_id = $1
	`, nvr.ID, nvr.LocationID, nvr.Host, nvr.Port, nvr.ControlPort, nvr.Username, nvr.PasswordEnc)
	return err
}

func (s *Store) DeleteNVR(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM nvrs WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
