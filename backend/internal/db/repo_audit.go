package db

import (
	"context"
	"encoding/json"
)

func (s *Store) InsertAuditLog(ctx context.Context, userID *int64, cameraID *int64, action string, details map[string]any, ip string) {
	if details == nil {
		details = map[string]any{}
	}
	raw, _ := json.Marshal(details)
	_, _ = s.Pool.Exec(ctx, `
		INSERT INTO audit_logs (user_id, camera_id, action, details, ip_address)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, cameraID, action, raw, ip)
}

func (s *Store) ListAuditLogs(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.Pool.Query(ctx, `
		SELECT a.id, a.user_id, COALESCE(u.username, ''), a.camera_id, a.action, a.details, a.ip_address, a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		var detailsRaw []byte
		if err := rows.Scan(&l.ID, &l.UserID, &l.Username, &l.CameraID, &l.Action, &detailsRaw, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, err
		}
		if len(detailsRaw) > 0 {
			_ = json.Unmarshal(detailsRaw, &l.Details)
		}
		if l.Details == nil {
			l.Details = map[string]any{}
		}
		logs = append(logs, l)
	}
	if logs == nil {
		logs = []AuditLog{}
	}
	return logs, rows.Err()
}
