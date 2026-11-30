package db

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

func (s *Store) ListModelMappings() ([]ModelMapping, error) {
	rows, err := s.sqlDB.Query(
		`SELECT id, source_model, target_model, enabled, note, created_at, updated_at
		 FROM model_mappings ORDER BY source_model ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ModelMapping, 0)
	for rows.Next() {
		var m ModelMapping
		var en int
		if err := rows.Scan(&m.ID, &m.SourceModel, &m.TargetModel, &en, &m.Note, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.Enabled = en != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) UpsertModelMapping(source, target, note string, enabled bool) (*ModelMapping, error) {
	source = strings.TrimSpace(source)
	target = strings.TrimSpace(target)
	if source == "" || target == "" {
		return nil, errors.New("源模型与目标模型均不能为空")
	}
	now := time.Now().Unix()
	en := 0
	if enabled {
		en = 1
	}
	_, err := s.sqlDB.Exec(
		`INSERT INTO model_mappings (source_model, target_model, enabled, note, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(source_model) DO UPDATE SET target_model=excluded.target_model, enabled=excluded.enabled, note=excluded.note, updated_at=excluded.updated_at`,
		source, target, en, strings.TrimSpace(note), now, now,
	)
	if err != nil {
		return nil, err
	}
	var m ModelMapping
	var enOut int
	err = s.sqlDB.QueryRow(
		`SELECT id, source_model, target_model, enabled, note, created_at, updated_at
		 FROM model_mappings WHERE source_model = ?`, source,
	).Scan(&m.ID, &m.SourceModel, &m.TargetModel, &enOut, &m.Note, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	m.Enabled = enOut != 0
	return &m, nil
}

func (s *Store) UpdateModelMapping(id int64, source, target, note *string, enabled *bool) (*ModelMapping, error) {
	var m ModelMapping
	var en int
	err := s.sqlDB.QueryRow(
		`SELECT id, source_model, target_model, enabled, note, created_at, updated_at FROM model_mappings WHERE id = ?`, id,
	).Scan(&m.ID, &m.SourceModel, &m.TargetModel, &en, &m.Note, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("映射规则不存在")
	}
	if err != nil {
		return nil, err
	}
	m.Enabled = en != 0
	if source != nil && strings.TrimSpace(*source) != "" {
		m.SourceModel = strings.TrimSpace(*source)
	}
	if target != nil && strings.TrimSpace(*target) != "" {
		m.TargetModel = strings.TrimSpace(*target)
	}
	if note != nil {
		m.Note = strings.TrimSpace(*note)
	}
	if enabled != nil {
		m.Enabled = *enabled
	}
	m.UpdatedAt = time.Now().Unix()
	enVal := 0
	if m.Enabled {
		enVal = 1
	}
	_, err = s.sqlDB.Exec(
		`UPDATE model_mappings SET source_model=?, target_model=?, enabled=?, note=?, updated_at=? WHERE id=?`,
		m.SourceModel, m.TargetModel, enVal, m.Note, m.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) DeleteModelMapping(id int64) error {
	res, err := s.sqlDB.Exec(`DELETE FROM model_mappings WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("映射规则不存在")
	}
	return nil
}
