package db

import (
	"database/sql"
	"strings"
	"time"
)

type LogQuery struct {
	Page        int
	PageSize    int
	Model       string
	APIKeyID    int64
	AccountName string
	Dialect     string
	StatusClass string // "ok" (2xx), "error" (>=400)
	Keyword     string
}

type LogSummary struct {
	TotalRequests    int64 `json:"total_requests"`
	ErrorRequests    int64 `json:"error_requests"`
	TotalPoints      int64 `json:"total_points"`
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	AvgLatencyMs     int64 `json:"avg_latency_ms"`
	AvgTTFTMs        int64 `json:"avg_ttft_ms"`
}

type LogListResult struct {
	Items    []RequestLog `json:"items"`
	Summary  LogSummary   `json:"summary"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

type DailyTrendPoint struct {
	Date     string `json:"date"`
	Requests int64  `json:"requests"`
	Errors   int64  `json:"errors"`
	Points   int64  `json:"points"`
	Tokens   int64  `json:"tokens"`
}

type ModelStat struct {
	Model    string `json:"model"`
	Requests int64  `json:"requests"`
	Points   int64  `json:"points"`
	Tokens   int64  `json:"tokens"`
}

type KeyUsageStat struct {
	KeyName  string `json:"key_name"`
	Requests int64  `json:"requests"`
	Points   int64  `json:"points"`
	Tokens   int64  `json:"tokens"`
}

type DashboardStats struct {
	TodayRequests int64             `json:"today_requests"`
	TodayErrors   int64             `json:"today_errors"`
	TodayPoints   int64             `json:"today_points"`
	TodayTokens   int64             `json:"today_tokens"`
	TotalRequests int64             `json:"total_requests"`
	TotalPoints   int64             `json:"total_points"`
	AvgLatencyMs  int64             `json:"avg_latency_ms"`
	AvgTTFTMs     int64             `json:"avg_ttft_ms"`
	Trend7d       []DailyTrendPoint `json:"trend_7d"`
	TopModels7d   []ModelStat       `json:"top_models_7d"`
	TopKeys7d     []KeyUsageStat    `json:"top_keys_7d"`
}

func (s *Store) InsertRequestLog(l RequestLog) error {
	if l.CreatedAt == 0 {
		l.CreatedAt = time.Now().Unix()
	}
	if len(l.ErrorMsg) > 500 {
		l.ErrorMsg = l.ErrorMsg[:500]
	}
	_, err := s.sqlDB.Exec(
		`INSERT INTO request_logs (
			request_id, created_at, api_key_id, api_key_name, account_id, account_name, dialect,
			requested_model, model, stream, status_code, latency_ms, ttft_ms, retry_count,
			prompt_tokens, completion_tokens, reasoning_tokens, points_consumed, client_ip, error_msg
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.RequestID, l.CreatedAt, l.APIKeyID, l.APIKeyName, l.AccountID, l.AccountName, l.Dialect,
		l.RequestedModel, l.Model, boolToInt(l.Stream), l.StatusCode, l.LatencyMs, l.TTFTMs, l.RetryCount,
		l.PromptTokens, l.CompletionTokens, l.ReasoningTokens, l.PointsConsumed, l.ClientIP, l.ErrorMsg,
	)
	return err
}

func buildLogWhere(q LogQuery) (string, []any) {
	var where []string
	var args []any
	if m := strings.TrimSpace(q.Model); m != "" {
		where = append(where, "(model = ? OR requested_model = ?)")
		args = append(args, m, m)
	}
	if q.APIKeyID > 0 {
		where = append(where, "api_key_id = ?")
		args = append(args, q.APIKeyID)
	}
	if acc := strings.TrimSpace(q.AccountName); acc != "" {
		where = append(where, "account_name = ?")
		args = append(args, acc)
	}
	if d := strings.TrimSpace(q.Dialect); d != "" {
		where = append(where, "dialect = ?")
		args = append(args, d)
	}
	switch strings.ToLower(strings.TrimSpace(q.StatusClass)) {
	case "ok":
		where = append(where, "status_code >= 200 AND status_code < 300")
	case "error":
		where = append(where, "status_code >= 400")
	}
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		where = append(where, "(request_id LIKE ? OR model LIKE ? OR requested_model LIKE ? OR account_name LIKE ? OR api_key_name LIKE ? OR error_msg LIKE ? OR client_ip LIKE ?)")
		args = append(args, like, like, like, like, like, like, like)
	}
	if len(where) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(where, " AND "), args
}

func (s *Store) QueryRequestLogs(q LogQuery) (*LogListResult, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 500 {
		q.PageSize = 30
	}

	whereSQL, args := buildLogWhere(q)
	var sum LogSummary
	if err := s.sqlDB.QueryRow(
		`SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(points_consumed), 0),
			COALESCE(SUM(prompt_tokens), 0),
			COALESCE(SUM(completion_tokens), 0),
			COALESCE(CAST(AVG(latency_ms) AS INTEGER), 0),
			COALESCE(CAST(AVG(CASE WHEN ttft_ms > 0 THEN ttft_ms END) AS INTEGER), 0)
		 FROM request_logs`+whereSQL, args...,
	).Scan(&sum.TotalRequests, &sum.ErrorRequests, &sum.TotalPoints, &sum.PromptTokens, &sum.CompletionTokens, &sum.AvgLatencyMs, &sum.AvgTTFTMs); err != nil {
		return nil, err
	}

	offset := (q.Page - 1) * q.PageSize
	listArgs := append(append([]any{}, args...), q.PageSize, offset)
	rows, err := s.sqlDB.Query(
		`SELECT id, request_id, created_at, api_key_id, api_key_name, account_id, account_name, dialect,
		        requested_model, model, stream, status_code, latency_ms, ttft_ms, retry_count,
		        prompt_tokens, completion_tokens, reasoning_tokens, points_consumed, client_ip, error_msg
		 FROM request_logs`+whereSQL+` ORDER BY id DESC LIMIT ? OFFSET ?`, listArgs...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]RequestLog, 0)
	for rows.Next() {
		var l RequestLog
		var keyID, accID sql.NullInt64
		var streamInt int
		if err := rows.Scan(
			&l.ID, &l.RequestID, &l.CreatedAt, &keyID, &l.APIKeyName, &accID, &l.AccountName, &l.Dialect,
			&l.RequestedModel, &l.Model, &streamInt, &l.StatusCode, &l.LatencyMs, &l.TTFTMs, &l.RetryCount,
			&l.PromptTokens, &l.CompletionTokens, &l.ReasoningTokens, &l.PointsConsumed, &l.ClientIP, &l.ErrorMsg,
		); err != nil {
			return nil, err
		}
		if keyID.Valid {
			v := keyID.Int64
			l.APIKeyID = &v
		}
		if accID.Valid {
			v := accID.Int64
			l.AccountID = &v
		}
		l.Stream = streamInt != 0
		items = append(items, l)
	}
	return &LogListResult{
		Items:    items,
		Summary:  sum,
		Total:    sum.TotalRequests,
		Page:     q.Page,
		PageSize: q.PageSize,
	}, rows.Err()
}

func (s *Store) ExportRequestLogs(q LogQuery, limit int) ([]RequestLog, error) {
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	whereSQL, args := buildLogWhere(q)
	listArgs := append(append([]any{}, args...), limit)
	rows, err := s.sqlDB.Query(
		`SELECT id, request_id, created_at, api_key_id, api_key_name, account_id, account_name, dialect,
		        requested_model, model, stream, status_code, latency_ms, ttft_ms, retry_count,
		        prompt_tokens, completion_tokens, reasoning_tokens, points_consumed, client_ip, error_msg
		 FROM request_logs`+whereSQL+` ORDER BY id DESC LIMIT ?`, listArgs...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]RequestLog, 0)
	for rows.Next() {
		var l RequestLog
		var keyID, accID sql.NullInt64
		var streamInt int
		if err := rows.Scan(
			&l.ID, &l.RequestID, &l.CreatedAt, &keyID, &l.APIKeyName, &accID, &l.AccountName, &l.Dialect,
			&l.RequestedModel, &l.Model, &streamInt, &l.StatusCode, &l.LatencyMs, &l.TTFTMs, &l.RetryCount,
			&l.PromptTokens, &l.CompletionTokens, &l.ReasoningTokens, &l.PointsConsumed, &l.ClientIP, &l.ErrorMsg,
		); err != nil {
			return nil, err
		}
		if keyID.Valid {
			v := keyID.Int64
			l.APIKeyID = &v
		}
		if accID.Valid {
			v := accID.Int64
			l.AccountID = &v
		}
		l.Stream = streamInt != 0
		items = append(items, l)
	}
	return items, rows.Err()
}

func (s *Store) ClearAllLogs() (int64, error) {
	res, err := s.sqlDB.Exec(`DELETE FROM request_logs`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) GetDashboardStats() (*DashboardStats, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	weekStart := todayStart - 6*86400

	st := &DashboardStats{
		Trend7d:     make([]DailyTrendPoint, 0, 7),
		TopModels7d: make([]ModelStat, 0),
		TopKeys7d:   make([]KeyUsageStat, 0),
	}

	_ = s.sqlDB.QueryRow(
		`SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(points_consumed), 0),
			COALESCE(SUM(prompt_tokens + completion_tokens), 0),
			COALESCE(CAST(AVG(latency_ms) AS INTEGER), 0),
			COALESCE(CAST(AVG(CASE WHEN ttft_ms > 0 THEN ttft_ms END) AS INTEGER), 0)
		 FROM request_logs WHERE created_at >= ?`, todayStart,
	).Scan(&st.TodayRequests, &st.TodayErrors, &st.TodayPoints, &st.TodayTokens, &st.AvgLatencyMs, &st.AvgTTFTMs)

	_ = s.sqlDB.QueryRow(
		`SELECT COUNT(*), COALESCE(SUM(points_consumed), 0) FROM request_logs`,
	).Scan(&st.TotalRequests, &st.TotalPoints)

	dayMap := make(map[string]DailyTrendPoint, 7)
	rows, err := s.sqlDB.Query(
		`SELECT
			strftime('%Y-%m-%d', created_at, 'unixepoch', 'localtime') AS day,
			COUNT(*),
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(points_consumed), 0),
			COALESCE(SUM(prompt_tokens + completion_tokens), 0)
		 FROM request_logs WHERE created_at >= ?
		 GROUP BY day ORDER BY day ASC`, weekStart,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var p DailyTrendPoint
			if err := rows.Scan(&p.Date, &p.Requests, &p.Errors, &p.Points, &p.Tokens); err == nil {
				dayMap[p.Date] = p
			}
		}
	}
	for i := 6; i >= 0; i-- {
		d := time.Unix(todayStart-int64(i)*86400, 0).Format("2006-01-02")
		if p, ok := dayMap[d]; ok {
			st.Trend7d = append(st.Trend7d, p)
		} else {
			st.Trend7d = append(st.Trend7d, DailyTrendPoint{Date: d})
		}
	}

	mrows, err := s.sqlDB.Query(
		`SELECT model, COUNT(*) AS cnt, COALESCE(SUM(points_consumed), 0), COALESCE(SUM(prompt_tokens + completion_tokens), 0)
		 FROM request_logs WHERE created_at >= ? AND model != ''
		 GROUP BY model ORDER BY cnt DESC LIMIT 8`, weekStart,
	)
	if err == nil {
		defer mrows.Close()
		for mrows.Next() {
			var ms ModelStat
			if err := mrows.Scan(&ms.Model, &ms.Requests, &ms.Points, &ms.Tokens); err == nil {
				st.TopModels7d = append(st.TopModels7d, ms)
			}
		}
	}

	krows, err := s.sqlDB.Query(
		`SELECT CASE WHEN api_key_name = '' THEN '控制台测试' ELSE api_key_name END AS kname,
		        COUNT(*) AS cnt, COALESCE(SUM(points_consumed), 0), COALESCE(SUM(prompt_tokens + completion_tokens), 0)
		 FROM request_logs WHERE created_at >= ?
		 GROUP BY kname ORDER BY points DESC, cnt DESC LIMIT 8`, weekStart,
	)
	if err == nil {
		defer krows.Close()
		for krows.Next() {
			var ks KeyUsageStat
			if err := krows.Scan(&ks.KeyName, &ks.Requests, &ks.Points, &ks.Tokens); err == nil {
				st.TopKeys7d = append(st.TopKeys7d, ks)
			}
		}
	}
	return st, nil
}

func (s *Store) PurgeOldLogs(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().Unix() - int64(retentionDays)*86400
	res, err := s.sqlDB.Exec(`DELETE FROM request_logs WHERE created_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
