package db

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const cameraSelectCols = `
	c.id, c.location_id, COALESCE(l.name, '') AS location_name,
	c.nvr_id, COALESCE(n.name, '') AS nvr_name,
	c.name, c.slug, c.brand, c.stream_protocol, c.control_protocol,
	c.host, c.port, c.control_port, c.username, c.password_enc,
	c.main_stream_uri, c.sub_stream_uri, c.channel,
	c.cloud_account_id, c.cloud_device_id, c.capabilities,
	c.status, c.last_seen_at, c.enabled, c.sort_order,
	c.created_at, c.updated_at
`

const cameraFromJoin = `
	FROM cameras c
	LEFT JOIN locations l ON l.id = c.location_id
	LEFT JOIN nvrs n ON n.id = c.nvr_id
`

func scanCamera(row pgx.Row) (*Camera, error) {
	var cam Camera
	var capBytes []byte
	err := row.Scan(
		&cam.ID, &cam.LocationID, &cam.LocationName,
		&cam.NVRID, &cam.NVRName,
		&cam.Name, &cam.Slug, &cam.Brand, &cam.StreamProtocol, &cam.ControlProtocol,
		&cam.Host, &cam.Port, &cam.ControlPort, &cam.Username, &cam.PasswordEnc,
		&cam.MainStreamURI, &cam.SubStreamURI, &cam.Channel,
		&cam.CloudAccountID, &cam.CloudDeviceID, &capBytes,
		&cam.Status, &cam.LastSeenAt, &cam.Enabled, &cam.SortOrder,
		&cam.CreatedAt, &cam.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	cam.HasPassword = cam.PasswordEnc != ""
	if len(capBytes) > 0 {
		_ = json.Unmarshal(capBytes, &cam.Capabilities)
	}
	return &cam, nil
}

func (s *Store) queryCameras(ctx context.Context, sql string, args ...any) ([]Camera, error) {
	rows, err := s.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Camera
	for rows.Next() {
		cam, err := scanCamera(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *cam)
	}
	if list == nil {
		list = []Camera{}
	}
	return list, rows.Err()
}

func (s *Store) ListCameras(ctx context.Context) ([]Camera, error) {
	return s.queryCameras(ctx, `SELECT `+cameraSelectCols+cameraFromJoin+` ORDER BY c.sort_order ASC, c.id ASC`)
}

func (s *Store) ListEnabledCameras(ctx context.Context) ([]Camera, error) {
	return s.queryCameras(ctx, `SELECT `+cameraSelectCols+cameraFromJoin+` WHERE c.enabled = TRUE ORDER BY c.sort_order ASC, c.id ASC`)
}

func (s *Store) ListCamerasByNVR(ctx context.Context, nvrID int64) ([]Camera, error) {
	return s.queryCameras(ctx, `SELECT `+cameraSelectCols+cameraFromJoin+` WHERE c.nvr_id = $1 ORDER BY c.channel ASC, c.sort_order ASC, c.id ASC`, nvrID)
}

func (s *Store) GetCameraByID(ctx context.Context, id int64) (*Camera, error) {
	row := s.Pool.QueryRow(ctx, `SELECT `+cameraSelectCols+cameraFromJoin+` WHERE c.id = $1`, id)
	cam, err := scanCamera(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cam, err
}

func (s *Store) GetCameraByNVRChannel(ctx context.Context, nvrID int64, channel int) (*Camera, error) {
	row := s.Pool.QueryRow(ctx, `SELECT `+cameraSelectCols+cameraFromJoin+` WHERE c.nvr_id = $1 AND c.channel = $2`, nvrID, channel)
	cam, err := scanCamera(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cam, err
}

func (s *Store) CreateCamera(ctx context.Context, cam Camera) (*Camera, error) {
	capJSON, _ := json.Marshal(cam.Capabilities)
	var id int64
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO cameras (
			location_id, nvr_id, name, slug, brand, stream_protocol, control_protocol,
			host, port, control_port, username, password_enc,
			main_stream_uri, sub_stream_uri, channel,
			cloud_account_id, cloud_device_id, capabilities,
			status, enabled, sort_order
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		RETURNING id
	`,
		cam.LocationID, cam.NVRID, cam.Name, cam.Slug, cam.Brand, cam.StreamProtocol, cam.ControlProtocol,
		cam.Host, cam.Port, cam.ControlPort, cam.Username, cam.PasswordEnc,
		cam.MainStreamURI, cam.SubStreamURI, cam.Channel,
		cam.CloudAccountID, cam.CloudDeviceID, capJSON,
		cam.Status, cam.Enabled, cam.SortOrder,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.GetCameraByID(ctx, id)
}

func (s *Store) UpdateCamera(ctx context.Context, id int64, cam Camera) (*Camera, error) {
	capJSON, _ := json.Marshal(cam.Capabilities)
	tag, err := s.Pool.Exec(ctx, `
		UPDATE cameras SET
			location_id = $2,
			nvr_id = $3,
			name = $4,
			slug = $5,
			brand = $6,
			stream_protocol = $7,
			control_protocol = $8,
			host = $9,
			port = $10,
			control_port = $11,
			username = $12,
			password_enc = $13,
			main_stream_uri = $14,
			sub_stream_uri = $15,
			channel = $16,
			cloud_account_id = $17,
			cloud_device_id = $18,
			capabilities = $19,
			enabled = $20,
			sort_order = $21,
			updated_at = NOW()
		WHERE id = $1
	`,
		id, cam.LocationID, cam.NVRID, cam.Name, cam.Slug, cam.Brand, cam.StreamProtocol, cam.ControlProtocol,
		cam.Host, cam.Port, cam.ControlPort, cam.Username, cam.PasswordEnc,
		cam.MainStreamURI, cam.SubStreamURI, cam.Channel,
		cam.CloudAccountID, cam.CloudDeviceID, capJSON,
		cam.Enabled, cam.SortOrder,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetCameraByID(ctx, id)
}

func (s *Store) UpdateCameraStatus(ctx context.Context, id int64, status string, seenAt *time.Time) error {
	_, err := s.Pool.Exec(ctx, `
		UPDATE cameras
		SET status = $2, last_seen_at = COALESCE($3, last_seen_at), updated_at = NOW()
		WHERE id = $1
	`, id, status, seenAt)
	return err
}

func (s *Store) UpdateCameraCapabilities(ctx context.Context, id int64, caps Capabilities) (*Camera, error) {
	capJSON, _ := json.Marshal(caps)
	tag, err := s.Pool.Exec(ctx, `
		UPDATE cameras
		SET capabilities = $2, updated_at = NOW()
		WHERE id = $1
	`, id, capJSON)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetCameraByID(ctx, id)
}

func (s *Store) DeleteCamera(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM cameras WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListCameraPresets(ctx context.Context, cameraID int64) ([]CameraPreset, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, camera_id, name, preset_token, sort_order, created_at
		FROM camera_presets
		WHERE camera_id = $1
		ORDER BY sort_order ASC, id ASC
	`, cameraID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var presets []CameraPreset
	for rows.Next() {
		var p CameraPreset
		if err := rows.Scan(&p.ID, &p.CameraID, &p.Name, &p.PresetToken, &p.SortOrder, &p.CreatedAt); err != nil {
			return nil, err
		}
		presets = append(presets, p)
	}
	if presets == nil {
		presets = []CameraPreset{}
	}
	return presets, rows.Err()
}

func (s *Store) CreateCameraPreset(ctx context.Context, p CameraPreset) (*CameraPreset, error) {
	out := &CameraPreset{}
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO camera_presets (camera_id, name, preset_token, sort_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, camera_id, name, preset_token, sort_order, created_at
	`, p.CameraID, p.Name, p.PresetToken, p.SortOrder).Scan(
		&out.ID, &out.CameraID, &out.Name, &out.PresetToken, &out.SortOrder, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GetCameraPreset(ctx context.Context, cameraID, presetID int64) (*CameraPreset, error) {
	out := &CameraPreset{}
	err := s.Pool.QueryRow(ctx, `
		SELECT id, camera_id, name, preset_token, sort_order, created_at
		FROM camera_presets
		WHERE id = $1 AND camera_id = $2
	`, presetID, cameraID).Scan(
		&out.ID, &out.CameraID, &out.Name, &out.PresetToken, &out.SortOrder, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) DeleteCameraPreset(ctx context.Context, cameraID, presetID int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM camera_presets WHERE id = $1 AND camera_id = $2`, presetID, cameraID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CheckUserCameraPermission verifies if a user can view/ptz a camera.
// Admins always have full access. If no explicit rows exist in user_camera_permissions for a viewer,
// default view is allowed and PTZ is denied unless granted.
func (s *Store) CheckUserCameraPermission(ctx context.Context, userID int64, role string, cameraID int64) (canView, canPTZ bool, err error) {
	if role == "admin" {
		return true, true, nil
	}
	var count int
	if err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_camera_permissions WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return false, false, err
	}
	if count == 0 {
		return true, false, nil
	}
	err = s.Pool.QueryRow(ctx, `
		SELECT can_view, can_ptz
		FROM user_camera_permissions
		WHERE user_id = $1 AND camera_id = $2
	`, userID, cameraID).Scan(&canView, &canPTZ)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	return canView, canPTZ, err
}
