package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// CapturedRequest は受信したHTTPリクエストの記録データです。
type CapturedRequest struct {
	Timestamp string              `json:"timestamp"`
	Method    string              `json:"method"`
	Path      string              `json:"path"`
	Query     map[string][]string `json:"query"`
	Headers   map[string][]string `json:"headers"`
	Body      string              `json:"body"`
	// 将来拡張用:
	// ContentHash string `json:"content_hash,omitempty"`
}

// RecordStore はリクエスト記録の保存・参照を抽象化するインターフェースです。
// 将来的に MySQLStore を実装して差し替えたり、ハッシュ計算を挟んだりできます。
type RecordStore interface {
	Save(ctx context.Context, req CapturedRequest) error
	Count(ctx context.Context) (int64, error)
	Close() error
}

// FileStore は指定ファイルに1行JSONとして追記する実装です。
type FileStore struct {
	mu   sync.Mutex
	file *os.File
}

func NewFileStore(filePath string) (*FileStore, error) {
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("ログファイルを開けません: %w", err)
	}
	return &FileStore{file: f}, nil
}

func (s *FileStore) Save(_ context.Context, req CapturedRequest) error {
	line, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("JSON変換エラー: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.file.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("ファイル書き込みエラー: %w", err)
	}
	return nil
}

// Count はファイルストアでは未対応（MySQL実装時にレコード数を返す想定）
func (s *FileStore) Count(_ context.Context) (int64, error) {
	return 0, fmt.Errorf("FileStore ではレコード数取得は未実装です（MySQL実装で対応予定）")
}

func (s *FileStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	return s.file.Close()
}

func NowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
