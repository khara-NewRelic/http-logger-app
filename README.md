
### このツールの起動方法
#### Step1. MySQLモードでサーバを起動
```sh
go run ./cmd/server \
  -addr :8080 \
  -storage mysql \
  -dsn "appuser:apppass@tcp(127.0.0.1:3306)/request_logs?parseTime=true&charset=utf8mb4"
```

#### Step2. クライアントを起動して定期送信
```sh
go run ./cmd/client -url http://localhost:8080/ingest -interval 2s
```

#### Step99. レコード数の確認
```sh
curl http://localhost:8080/count
```










#### ターミナル1: サーバ起動
```sh
go run ./cmd/server -addr :8080 -log ./received_requests.jsonl
```

#### ターミナル2: クライアント起動（2秒おきに送信）
```sh
go run ./cmd/client -url http://localhost:8080/api/data -interval 2s
```

# 環境準備 (Ubuntuの例)
#### Step1. MySQL インストールと起動確認

```sh
# パッケージ一覧の更新と MySQL サーバのインストール
sudo apt update
sudo apt install -y mysql-server

# 稼働状態の確認（active (running) になればOK）
sudo systemctl status mysql
```

#### Step2. DB・アプリ用ユーザー・テーブルの作成
MySQL にログインします。
```sh
sudo mysql
```

MySQL のプロンプト（mysql>）が表示されたら、以下の SQL を実行します（パスワードの 'StrongPassword123!' は任意の値に変更してください）。
```sql
-- 1. データベース作成
CREATE DATABASE IF NOT EXISTS request_logs
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

-- 2. アプリケーション用ユーザー作成と権限付与（ローカル接続向け）
CREATE USER IF NOT EXISTS 'appuser'@'localhost' IDENTIFIED BY 'StrongPassword123!';
GRANT ALL PRIVILEGES ON request_logs.* TO 'appuser'@'localhost';
FLUSH PRIVILEGES;

-- 3. テーブル作成
USE request_logs;

CREATE TABLE IF NOT EXISTS captured_requests (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  received_at DATETIME(6) NOT NULL,
  method VARCHAR(16) NOT NULL,
  path VARCHAR(512) NOT NULL,
  query_json JSON NOT NULL,
  headers_json JSON NOT NULL,
  body_text MEDIUMTEXT NOT NULL,
  content_hash CHAR(64) NOT NULL,
  PRIMARY KEY (id),
  KEY idx_content_hash (content_hash),
  KEY idx_received_at (received_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 確認して終了
SHOW TABLES;
EXIT;
```

#### Step3. Go プロジェクト側の準備（ドライバ追加）
プロジェクトルート（go.mod があるディレクトリ）に移動し、go-sql-driver/mysql を導入します（Go 1.25 以上が前提です）。
```sh
cd /path/to/http-logger-app
go mod tidy
go get github.com/go-sql-driver/mysql
```

internal/store/store.go、internal/store/mysql_store.go、cmd/server/main.go、cmd/client/main.go が配置されている状態で、一度ビルドが通るか確認します。
```sh
go build ./...
```