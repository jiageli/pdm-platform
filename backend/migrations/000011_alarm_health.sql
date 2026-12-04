-- P0-B 000011: alarms, change feed and health ledger
CREATE TABLE IF NOT EXISTS alarms (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  dedup_key CHAR(64) NOT NULL,
  equipment_id BIGINT UNSIGNED NOT NULL,
  point_id BIGINT UNSIGNED NULL,
  param_code VARCHAR(64) NOT NULL DEFAULT '',
  alarm_type VARCHAR(16) NOT NULL,
  level VARCHAR(16) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'OPEN',
  value DOUBLE NOT NULL DEFAULT 0,
  threshold_value DOUBLE NULL,
  first_ts DATETIME(3) NOT NULL,
  last_ts DATETIME(3) NOT NULL,
  occurrence_count INT NOT NULL DEFAULT 1,
  score_delta INT NOT NULL DEFAULT 0,
  deduction_applied TINYINT(1) NOT NULL DEFAULT 0,
  restored TINYINT(1) NOT NULL DEFAULT 0,
  handled_by BIGINT UNSIGNED NULL,
  handled_at DATETIME(3) NULL,
  handle_note VARCHAR(512) NOT NULL DEFAULT '',
  version INT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_alarms_dedup (dedup_key),
  KEY idx_alarms_eq_status (equipment_id, status, level, last_ts),
  KEY idx_alarms_point_created (point_id, created_at),
  KEY idx_alarms_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS alarm_changes (
  seq BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  alarm_id BIGINT UNSIGNED NOT NULL,
  change_type VARCHAR(16) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (seq),
  KEY idx_changes_alarm (alarm_id),
  KEY idx_changes_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS health_scores (
  equipment_id BIGINT UNSIGNED NOT NULL,
  score INT NOT NULL DEFAULT 100,
  level VARCHAR(32) NOT NULL DEFAULT 'HEALTHY',
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  version INT NOT NULL DEFAULT 1,
  PRIMARY KEY (equipment_id),
  CONSTRAINT chk_health_score CHECK (score BETWEEN 0 AND 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS health_deductions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  equipment_id BIGINT UNSIGNED NOT NULL,
  dedup_key CHAR(64) NOT NULL,
  stat_date DATE NOT NULL,
  rule_code VARCHAR(32) NOT NULL DEFAULT '',
  delta INT NOT NULL,
  alarm_id BIGINT UNSIGNED NOT NULL,
  restored TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_health_deduction (equipment_id, dedup_key, stat_date),
  KEY idx_deduction_alarm (alarm_id),
  KEY idx_deduction_restored (equipment_id, restored)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
