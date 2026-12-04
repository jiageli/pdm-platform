-- P0-B 000012: quality events, collector heartbeats and device credentials
CREATE TABLE IF NOT EXISTS quality_events (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  equipment_id BIGINT UNSIGNED NOT NULL,
  point_id BIGINT UNSIGNED NULL,
  type VARCHAR(32) NOT NULL,
  ts DATETIME(3) NOT NULL,
  detail_json LONGTEXT NULL,
  request_id VARCHAR(64) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_quality_eq_type_ts (equipment_id, type, ts),
  KEY idx_quality_point_ts (point_id, ts)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS collector_heartbeats (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  device_id BIGINT UNSIGNED NOT NULL,
  agent_version VARCHAR(64) NOT NULL DEFAULT '',
  buffered INT NOT NULL DEFAULT 0,
  last_ts DATETIME(3) NULL,
  sent_at DATETIME(3) NOT NULL,
  request_id VARCHAR(64) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_heartbeat_device_time (device_id, created_at),
  KEY idx_heartbeat_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS device_credentials (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  equipment_id BIGINT UNSIGNED NOT NULL,
  name VARCHAR(64) NOT NULL,
  token_prefix VARCHAR(32) NOT NULL DEFAULT '',
  token_sha256 CHAR(64) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
  expires_at DATETIME(3) NOT NULL,
  last_used_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  revoked_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_device_token_sha (token_sha256),
  KEY idx_device_credentials_eq (equipment_id),
  KEY idx_device_credentials_expiry (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
