package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"http-logger-app/internal/store"
)

type ServerApp struct {
	recordStore store.RecordStore
	maxBodySize int64
}

func NewServerApp(s store.RecordStore) *ServerApp {
	return &ServerApp{
		recordStore: s,
		maxBodySize: 10 << 20, // 10MB上限
	}
}

func (a *ServerApp) handleIngest(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, a.maxBodySize))
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	query := r.URL.Query()
	headers := r.Header.Clone()
	bodyStr := string(bodyBytes)

	captured := store.CapturedRequest{
		Timestamp:   store.NowRFC3339(),
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       query,
		Headers:     headers,
		Body:        bodyStr,
		ContentHash: store.ComputeHash(r.Method, r.URL.Path, query, headers, bodyStr),
	}

	if err := a.recordStore.Save(r.Context(), captured); err != nil {
		log.Printf("保存エラー: %v", err)
		http.Error(w, "failed to save request", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":       "ok",
		"content_hash": captured.ContentHash,
	})
}

func (a *ServerApp) handleCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	count, err := a.recordStore.Count(r.Context())
	if err != nil {
		log.Printf("件数取得エラー: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int64{
		"count": count,
	})
}

func main() {
	addr := flag.String("addr", ":8080", "リッスンするアドレスとポート (例: :8080)")
	storageType := flag.String("storage", "file", "保存先ストア種別 (file または mysql)")
	logFile := flag.String("log", "requests.jsonl", "storage=file 時の1行ログファイルパス")
	dsn := flag.String("dsn", "", "storage=mysql 時のMySQL DSN (例: user:pass@tcp(127.0.0.1:3306)/request_logs?parseTime=true&charset=utf8mb4)")
	certFile := flag.String("cert", "", "HTTPS用 TLS 証明書ファイルパス (指定時HTTPS)")
	keyFile := flag.String("key", "", "HTTPS用 TLS 秘密鍵ファイルパス (指定時HTTPS)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var (
		recStore store.RecordStore
		err      error
	)

	switch *storageType {
	case "file":
		recStore, err = store.NewFileStore(*logFile)
	case "mysql":
		if *dsn == "" {
			log.Fatal("storage=mysql の場合は -dsn を指定してください")
		}
		recStore, err = store.NewMySQLStore(ctx, *dsn)
	default:
		log.Fatalf("未対応の -storage 指定です: %s (file または mysql を指定)", *storageType)
	}
	if err != nil {
		log.Fatalf("ストア初期化失敗: %v", err)
	}
	defer func() {
		if err := recStore.Close(); err != nil {
			log.Printf("ストアクローズエラー: %v", err)
		}
	}()

	app := NewServerApp(recStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/count", app.handleCount)
	mux.HandleFunc("/", app.handleIngest)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	go func() {
		var serveErr error
		if *certFile != "" && *keyFile != "" {
			log.Printf("HTTPSサーバ起動中: https://localhost%s (storage=%s)", *addr, *storageType)
			serveErr = srv.ListenAndServeTLS(*certFile, *keyFile)
		} else {
			log.Printf("HTTPサーバ起動中: http://localhost%s (storage=%s)", *addr, *storageType)
			serveErr = srv.ListenAndServe()
		}
		if serveErr != nil && serveErr != http.ErrServerClosed {
			log.Fatalf("サーバ異常終了: %v", serveErr)
		}
	}()

	<-ctx.Done()
	log.Println("シャットダウン中...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("グレースフルシャットダウン失敗: %v", err)
	}
	fmt.Println("サーバを停止しました。")
}
