package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLStore struct {
	db *sql.DB
}

// NewMySQLStore は DSN を受け取り、コネクションプールを初期化して疎通確認を行います。
// DSN例: "appuser:apppass@tcp(127.0.0.1:3306)/request_logs?parseTime=true&charset=utf8mb4"
func NewMySQLStore(ctx context.Context, dsn string) (*MySQLStore, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("MySQLオープン失敗: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(3 * time.Minute) // ミドルウェアやMySQL側のアイドル切断より短めに設定

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("MySQL接続確認失敗: %w", err)
	}

	return &MySQLStore{db: db}, nil
}

func (s *MySQLStore) Save(ctx context.Context, req CapturedRequest) error {
	queryJSON, err := json.Marshal(req.Query)
	if err != nil {
		return fmt.Errorf("query JSON変換エラー: %w", err)
	}
	headersJSON, err := json.Marshal(req.Headers)
	if err != nil {
		return fmt.Errorf("headers JSON変換エラー: %w", err)
	}

	receivedAt, err := time.Parse(time.RFC3339Nano, req.Timestamp)
	if err != nil {
		receivedAt = time.Now().UTC()
	}

	const insertSQL = `
		INSERT INTO captured_requests (
			received_at, method, path, query_json, headers_json, body_text, content_hash
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	if _, err := s.db.ExecContext(
		ctx,
		insertSQL,
		receivedAt.UTC(),
		req.Method,
		req.Path,
		string(queryJSON),
		string(headersJSON),
		req.Body,
		req.ContentHash,
	); err != nil {
		return fmt.Errorf("MySQL INSERT失敗: %w", err)
	}

	return nil
}

func (s *MySQLStore) Count(ctx context.Context) (int64, error) {
	const countSQL = `SELECT COUNT(*) FROM captured_requests`
	var count int64
	if err := s.db.QueryRowContext(ctx, countSQL).Scan(&count); err != nil {
		return 0, fmt.Errorf("MySQL COUNT失敗: %w", err)
	}
	return count, nil
}

func (s *MySQLStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}
