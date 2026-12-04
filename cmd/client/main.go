package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const alphaNum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randIntInclusive(rng *rand.Rand, minVal, maxVal int) int {
	return minVal + rng.Intn(maxVal-minVal+1)
}

func randString(rng *rand.Rand, length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = alphaNum[rng.Intn(len(alphaNum))]
	}
	return string(b)
}

// randStringOrNumber はランダムな文字列または数値を返します。
func randStringOrNumber(rng *rand.Rand) string {
	if rng.Intn(2) == 0 {
		return fmt.Sprintf("%d", randIntInclusive(rng, 0, 1_000_000))
	}
	return randString(rng, randIntInclusive(rng, 4, 12))
}

func buildRandomRequest(ctx context.Context, rng *rand.Rand, baseURL string) (*http.Request, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("URLパース失敗: %w", err)
	}

	// クエリパラメータを 1〜5 個追加
	q := u.Query()
	paramCount := randIntInclusive(rng, 1, 5)
	for i := 0; i < paramCount; i++ {
		key := fmt.Sprintf("p_%s", randString(rng, randIntInclusive(rng, 3, 7)))
		val := randStringOrNumber(rng)
		q.Add(key, val)
	}
	u.RawQuery = q.Encode()

	// ボディを 100〜200 文字のランダム文字列で生成
	bodyLen := randIntInclusive(rng, 100, 200)
	bodyStr := randString(rng, bodyLen)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewBufferString(bodyStr))
	if err != nil {
		return nil, fmt.Errorf("リクエスト生成失敗: %w", err)
	}

	// X- で始まるランダムヘッダを 2〜3 個追加
	headerCount := randIntInclusive(rng, 2, 3)
	for i := 0; i < headerCount; i++ {
		headerName := fmt.Sprintf("X-%s", randString(rng, randIntInclusive(rng, 4, 10)))
		headerVal := randStringOrNumber(rng)
		req.Header.Set(headerName, headerVal)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")

	return req, nil
}

func main() {
	targetURL := flag.String("url", "http://localhost:8080/ingest", "送信先URL (HTTP/HTTPS)")
	interval := flag.Duration("interval", 3*time.Second, "送信間隔 (例: 2s, 500ms)")
	insecure := flag.Bool("insecure", false, "HTTPS時にTLS証明書の検証をスキップする (自己署名テスト用)")
	flag.Parse()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: *insecure, //nolint:gosec // ローカル検証用途のオプション
			},
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sendOnce := func() {
		req, err := buildRandomRequest(ctx, rng, *targetURL)
		if err != nil {
			log.Printf("リクエスト作成エラー: %v", err)
			return
		}

		resp, err := httpClient.Do(req)
		if err != nil {
			log.Printf("送信エラー (%s): %v", req.URL.String(), err)
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)

		log.Printf("送信完了: status=%d params=%d body_len=%d",
			resp.StatusCode, len(req.URL.Query()), req.ContentLength)
	}

	log.Printf("クライアント起動: target=%s interval=%s", *targetURL, *interval)
	sendOnce()

	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("クライアントを停止します。")
			return
		case <-ticker.C:
			sendOnce()
		}
	}
}
