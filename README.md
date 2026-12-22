
### このツールの起動方法
#### ターミナル1: サーバ起動
go run ./cmd/server -addr :8080 -log ./received_requests.jsonl

#### ターミナル2: クライアント起動（2秒おきに送信）
go run ./cmd/client -url http://localhost:8080/api/data -interval 2s