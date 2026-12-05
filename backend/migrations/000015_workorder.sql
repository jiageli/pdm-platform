-- P1 000015: work orders and append-only transition log
CREATE TABLE IF NOT EXISTS workorders (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  order_no VARCHAR(48) NOT NULL,
  org_id BIGINT UNSIGNED NOT NULL,
  equipment_id BIGINT UNSIGNED NOT NULL,
  fault_id BIGINT UNSIGNED NULL,
  hazard_id BIGINT UNSIGNED NULL,
  type VARCHAR(16) NOT NULL DEFAULT 'REPAIR',
  priority VARCHAR(16) NOT NULL DEFAULT 'NORMAL',
  status VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  title VARCHAR(128) NOT NULL,
  description VARCHAR(2048) NOT NULL DEFAULT '',
  assignee_id BIGINT UNSIGNED NULL,
  due_at DATETIME(3) NULL,
  started_at DATETIME(3) NULL,
  done_at DATETIME(3) NULL,
  closed_at DATETIME(3) NULL,
  close_note VARCHAR(512) NOT NULL DEFAULT '',
  version INT NOT NULL DEFAULT 1,
  created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_workorder_no (order_no),
  KEY idx_workorder_org_status (org_id, status, due_at),
  KEY idx_workorder_assignee (assignee_id, status),
  KEY idx_workorder_eq (equipment_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS workorder_events (
  seq BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  workorder_id BIGINT UNSIGNED NOT NULL,
  action VARCHAR(16) NOT NULL,
  from_status VARCHAR(16) NOT NULL DEFAULT '',
  to_status VARCHAR(16) NOT NULL DEFAULT '',
  actor_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  note VARCHAR(512) NOT NULL DEFAULT '',
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (seq),
  KEY idx_workorder_event (workorder_id, seq)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
