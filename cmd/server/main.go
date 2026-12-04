package main

import (
	"context"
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

	// 将来ここで bodyBytes / query / headers を正規化して SHA-256 ハッシュ化する想定
	captured := store.CapturedRequest{
		Timestamp: store.NowRFC3339(),
		Method:    r.Method,
		Path:      r.URL.Path,
		Query:     r.URL.Query(),
		Headers:   r.Header.Clone(),
		Body:      string(bodyBytes),
	}

	if err := a.recordStore.Save(r.Context(), captured); err != nil {
		log.Printf("保存エラー: %v", err)
		http.Error(w, "failed to save request", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func main() {
	addr := flag.String("addr", ":8080", "リッスンするアドレスとポート (例: :8080)")
	logFile := flag.String("log", "requests.jsonl", "1行ログを保存するファイルパス")
	certFile := flag.String("cert", "", "HTTPS用 TLS 証明書ファイルパス (指定時HTTPS)")
	keyFile := flag.String("key", "", "HTTPS用 TLS 秘密鍵ファイルパス (指定時HTTPS)")
	flag.Parse()

	fileStore, err := store.NewFileStore(*logFile)
	if err != nil {
		log.Fatalf("ストア初期化失敗: %v", err)
	}
	defer func() {
		if err := fileStore.Close(); err != nil {
			log.Printf("ストアクローズエラー: %v", err)
		}
	}()

	app := NewServerApp(fileStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/", app.handleIngest)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		var serveErr error
		if *certFile != "" && *keyFile != "" {
			log.Printf("HTTPSサーバ起動中: https://localhost%s (log=%s)", *addr, *logFile)
			serveErr = srv.ListenAndServeTLS(*certFile, *keyFile)
		} else {
			log.Printf("HTTPサーバ起動中: http://localhost%s (log=%s)", *addr, *logFile)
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
