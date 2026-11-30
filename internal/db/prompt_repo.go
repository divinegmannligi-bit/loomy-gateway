package db

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

func normalizeInjectMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "append":
		return "append"
	case "replace":
		return "replace"
	default:
		return "prepend"
	}
}

func (s *Store) ListModelPrompts() ([]ModelPrompt, error) {
	rows, err := s.sqlDB.Query(
		`SELECT id, model_pattern, system_prompt, inject_mode, enabled, note, created_at, updated_at
		 FROM model_prompts ORDER BY CASE WHEN model_pattern = '*' THEN 1 ELSE 0 END ASC, model_pattern ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ModelPrompt, 0)
	for rows.Next() {
		var p ModelPrompt
		var en int
		if err := rows.Scan(&p.ID, &p.ModelPattern, &p.SystemPrompt, &p.InjectMode, &en, &p.Note, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Enabled = en != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) UpsertModelPrompt(pattern, prompt, mode, note string, enabled bool) (*ModelPrompt, error) {
	pattern = strings.TrimSpace(pattern)
	prompt = strings.TrimSpace(prompt)
	if pattern == "" {
		return nil, errors.New("模型名称或匹配模式不能为空（可用 * 表示全局默认）")
	}
	if prompt == "" {
		return nil, errors.New("提示词内容不能为空")
	}
	mode = normalizeInjectMode(mode)
	now := time.Now().Unix()

	_, err := s.sqlDB.Exec(
		`INSERT INTO model_prompts (model_pattern, system_prompt, inject_mode, enabled, note, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(model_pattern) DO UPDATE SET
			system_prompt=excluded.system_prompt,
			inject_mode=excluded.inject_mode,
			enabled=excluded.enabled,
			note=excluded.note,
			updated_at=excluded.updated_at`,
		pattern, prompt, mode, boolToInt(enabled), strings.TrimSpace(note), now, now,
	)
	if err != nil {
		return nil, err
	}
	var p ModelPrompt
	var en int
	err = s.sqlDB.QueryRow(
		`SELECT id, model_pattern, system_prompt, inject_mode, enabled, note, created_at, updated_at
		 FROM model_prompts WHERE model_pattern = ?`, pattern,
	).Scan(&p.ID, &p.ModelPattern, &p.SystemPrompt, &p.InjectMode, &en, &p.Note, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	p.Enabled = en != 0
	return &p, nil
}

func (s *Store) UpdateModelPrompt(id int64, pattern, prompt, mode, note *string, enabled *bool) (*ModelPrompt, error) {
	var p ModelPrompt
	var en int
	err := s.sqlDB.QueryRow(
		`SELECT id, model_pattern, system_prompt, inject_mode, enabled, note, created_at, updated_at
		 FROM model_prompts WHERE id = ?`, id,
	).Scan(&p.ID, &p.ModelPattern, &p.SystemPrompt, &p.InjectMode, &en, &p.Note, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("提示词规则不存在")
	}
	if err != nil {
		return nil, err
	}
	p.Enabled = en != 0
	if pattern != nil && strings.TrimSpace(*pattern) != "" {
		p.ModelPattern = strings.TrimSpace(*pattern)
	}
	if prompt != nil && strings.TrimSpace(*prompt) != "" {
		p.SystemPrompt = strings.TrimSpace(*prompt)
	}
	if mode != nil && strings.TrimSpace(*mode) != "" {
		p.InjectMode = normalizeInjectMode(*mode)
	}
	if note != nil {
		p.Note = strings.TrimSpace(*note)
	}
	if enabled != nil {
		p.Enabled = *enabled
	}
	p.UpdatedAt = time.Now().Unix()
	_, err = s.sqlDB.Exec(
		`UPDATE model_prompts SET model_pattern=?, system_prompt=?, inject_mode=?, enabled=?, note=?, updated_at=? WHERE id=?`,
		p.ModelPattern, p.SystemPrompt, p.InjectMode, boolToInt(p.Enabled), p.Note, p.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeleteModelPrompt(id int64) error {
	res, err := s.sqlDB.Exec(`DELETE FROM model_prompts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("提示词规则不存在")
	}
	return nil
}
