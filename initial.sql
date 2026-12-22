CREATE DATABASE IF NOT EXISTS request_logs
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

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