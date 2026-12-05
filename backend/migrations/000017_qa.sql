-- P1 000017: owner-private QA sessions and messages
CREATE TABLE IF NOT EXISTS qa_sessions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  org_id BIGINT UNSIGNED NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  title VARCHAR(128) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
  message_count INT NOT NULL DEFAULT 0,
  last_message_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at DATETIME(3) NULL,
  PRIMARY KEY (id),
  KEY idx_qa_session_owner (user_id, deleted_at, updated_at),
  KEY idx_qa_session_org (org_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS qa_messages (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  session_id BIGINT UNSIGNED NOT NULL,
  org_id BIGINT UNSIGNED NOT NULL,
  user_id BIGINT UNSIGNED NOT NULL,
  role VARCHAR(16) NOT NULL,
  content TEXT NOT NULL,
  citations_json TEXT NULL,
  status VARCHAR(16) NOT NULL DEFAULT '',
  source VARCHAR(16) NOT NULL DEFAULT '',
  model_version VARCHAR(96) NOT NULL DEFAULT '',
  degraded TINYINT(1) NOT NULL DEFAULT 0,
  degraded_reason VARCHAR(255) NOT NULL DEFAULT '',
  feedback_rating VARCHAR(16) NOT NULL DEFAULT '',
  feedback_reason VARCHAR(500) NOT NULL DEFAULT '',
  regenerated_from BIGINT UNSIGNED NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_qa_message_session (session_id, created_at, id),
  KEY idx_qa_message_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
