-- P0-A 000005: two-phase import batches (idempotent commit)
CREATE TABLE IF NOT EXISTS equipment_import_batches (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  batch_no VARCHAR(64) NOT NULL,
  file_name VARCHAR(255) NOT NULL DEFAULT '',
  file_sha256 CHAR(64) NOT NULL DEFAULT '',
  status VARCHAR(16) NOT NULL,
  total_rows INT NOT NULL DEFAULT 0,
  valid_rows INT NOT NULL DEFAULT 0,
  invalid_rows INT NOT NULL DEFAULT 0,
  report_json LONGTEXT NULL,
  result_json LONGTEXT NULL,
  payload_json LONGTEXT NULL,
  created_by BIGINT UNSIGNED NOT NULL,
  committed_at DATETIME(3) NULL,
  version INT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_import_batches_batch_no (batch_no),
  KEY idx_import_batches_status (status),
  KEY idx_import_batches_created_by (created_by)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
