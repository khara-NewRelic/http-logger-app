package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type CapturedRequest struct {
	Timestamp   string              `json:"timestamp"`
	Method      string              `json:"method"`
	Path        string              `json:"path"`
	Query       map[string][]string `json:"query"`
	Headers     map[string][]string `json:"headers"`
	Body        string              `json:"body"`
	ContentHash string              `json:"content_hash"`
}

// ComputeHash は method, path, query, headers, body から決定論的な SHA-256 ハッシュを生成します。
func ComputeHash(method, path string, query, headers map[string][]string, body string) string {
	var b strings.Builder
	b.WriteString("method=")
	b.WriteString(method)
	b.WriteString("\npath=")
	b.WriteString(path)
	b.WriteString("\nquery=")
	b.WriteString(formatSortedMultiMap(query))
	b.WriteString("\nheaders=")
	b.WriteString(formatSortedMultiMap(headers))
	b.WriteString("\nbody=")
	b.WriteString(body)

	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func formatSortedMultiMap(m map[string][]string) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(k)
		sb.WriteByte('=')
		vals := append([]string(nil), m[k]...)
		sort.Strings(vals)
		sb.WriteString(strings.Join(vals, "|"))
	}
	sb.WriteByte('}')
	return sb.String()
}

type RecordStore interface {
	Save(ctx context.Context, req CapturedRequest) error
	Count(ctx context.Context) (int64, error)
	Close() error
}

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

func (s *FileStore) Count(_ context.Context) (int64, error) {
	return 0, fmt.Errorf("FileStore ではレコード数取得は未実装です")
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
