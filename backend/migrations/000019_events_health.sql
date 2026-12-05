-- P1 000019: health change ledger and equipment archive read model
CREATE TABLE IF NOT EXISTS health_changes (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  equipment_id BIGINT UNSIGNED NOT NULL,
  org_id BIGINT UNSIGNED NOT NULL,
  delta INT NOT NULL,
  score_before INT NOT NULL,
  score_after INT NOT NULL,
  reason_type VARCHAR(32) NOT NULL,
  reason_id VARCHAR(64) NOT NULL,
  dedup_key VARCHAR(96) NOT NULL,
  note VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_health_change_dedup (dedup_key),
  KEY idx_health_change_eq (equipment_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS equipment_events (
  seq BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  org_id BIGINT UNSIGNED NOT NULL,
  equipment_id BIGINT UNSIGNED NOT NULL,
  event_type VARCHAR(16) NOT NULL,
  ref_type VARCHAR(16) NOT NULL,
  ref_id VARCHAR(64) NOT NULL,
  title VARCHAR(128) NOT NULL,
  summary VARCHAR(512) NOT NULL DEFAULT '',
  occurred_at DATETIME(3) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (seq),
  UNIQUE KEY uk_event_ref (event_type, ref_id),
  KEY idx_event_eq_occurred (equipment_id, occurred_at, seq),
  KEY idx_event_org (org_id, occurred_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
