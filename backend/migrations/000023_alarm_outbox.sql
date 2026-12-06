-- P2 000023: durable alarm outbox. Local alarm creation never depends on the
-- platform being reachable; the worker pushes rows in id order.
CREATE TABLE IF NOT EXISTS alarm_outbox (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  batch_key VARCHAR(64) NOT NULL,
  alarm_id BIGINT UNSIGNED NOT NULL,
  event_id VARCHAR(96) NOT NULL,
  payload_json LONGTEXT NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  attempts INT NOT NULL DEFAULT 0,
  next_retry_at DATETIME(3) NULL,
  last_error VARCHAR(512) NOT NULL DEFAULT '',
  receipt_json LONGTEXT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  sent_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_outbox_batch_alarm (batch_key, alarm_id),
  UNIQUE KEY uk_outbox_event (event_id),
  KEY idx_outbox_scan (status, next_retry_at, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
