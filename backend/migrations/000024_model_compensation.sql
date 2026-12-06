-- P2 000024: model compensation with a stable requestId per advice.
CREATE TABLE IF NOT EXISTS advice_compensations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  advice_id BIGINT UNSIGNED NOT NULL,
  request_id VARCHAR(80) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  attempts INT NOT NULL DEFAULT 0,
  last_error VARCHAR(512) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_comp_advice (advice_id),
  UNIQUE KEY uk_comp_request (request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
