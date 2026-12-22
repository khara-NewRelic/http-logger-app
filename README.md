# 環境準備 (Ubuntuの例)
#### Step0. Goのインストール
```sh
sudo apt update
sudo apt install -y golang
```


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

#### Step3. Gitからレポジトリをクローンする
```sh
git clone https://github.com/khara-NewRelic/http-logger-app.git
cd http-logger-app
```

#### Step4. Go プロジェクト側の準備（ドライバ追加）- この作業不要かも...
プロジェクトルート（go.mod があるディレクトリ）に移動し、go-sql-driver/mysql を導入します（Go 1.25 以上が前提です）。
```sh
go mod tidy
go get github.com/go-sql-driver/mysql
```



#### Step5. ツールの起動
##### Step5-1. MySQLモードでサーバを起動
```sh
go run ./cmd/server \
  -addr :8080 \
  -storage mysql \
  -dsn 'appuser:StrongPassword123!@tcp(127.0.0.1:3306)/request_logs?parseTime=true&charset=utf8mb4'
```

メンテナンス用コマンド(mySQLではなくファイルに出力)
```sh
go run ./cmd/server -addr :8080 -storage file -log ./received_requests.jsonl
```

##### Step5-2. クライアントを起動して定期送信
```sh
go run ./cmd/client -url http://localhost:8080/ingest -interval 2s
```

##### Step5-99. レコード数の確認
```sh
curl http://localhost:8080/count
```

## メモ - ログの文字化け機能

サーバ側の標準出力される内容をUTF-8に統一したい場合、message.goの内容を変更することで修正可能
1. decoded = ...の行のコメントを外す
2. コメントされているreturn ...の行のコメントを外す
3. もう一方のretun ...の行をコメントに入れる

```go
func (msg SJISMessage) Format() (encodingName string, text string) {
	//decoded := mustDecodeToUTF8(japanese.ShiftJIS.NewDecoder(), []byte(msg))
	//return "Shift-JIS", decoded
	return "Shift-JIS", string(msg) //わざと文字化けを起こす
}

func (msg EUCJPMessage) Format() (encodingName string, text string) {
	//decoded := mustDecodeToUTF8(japanese.EUCJP.NewDecoder(), []byte(msg))
	//return "EUC-JP", decoded
	return "EUC-JP", string(msg) //わざと文字化けを起こす
}

func (msg UTF8Message) Format() (encodingName string, text string) {
	return "UTF-8", string(msg)
}
```
##### 補足 - 文字化けを防ぎたい場合の例
```go
func (msg SJISMessage) Format() (encodingName string, text string) {
	decoded := mustDecodeToUTF8(japanese.ShiftJIS.NewDecoder(), []byte(msg))
	return "Shift-JIS", decoded
	//return "Shift-JIS", string(msg) //わざと文字化けを起こす
}

func (msg EUCJPMessage) Format() (encodingName string, text string) {
	decoded := mustDecodeToUTF8(japanese.EUCJP.NewDecoder(), []byte(msg))
	return "EUC-JP", decoded
	//return "EUC-JP", string(msg) //わざと文字化けを起こす
}

func (msg UTF8Message) Format() (encodingName string, text string) {
	return "UTF-8", string(msg)
}
```