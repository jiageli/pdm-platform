-- P2 000022: platform identity mapping, sync batches and menu mappings
ALTER TABLE org_nodes
  ADD COLUMN external_id VARCHAR(64) NULL,
  ADD UNIQUE KEY uk_org_nodes_external (external_id);

ALTER TABLE users
  ADD COLUMN external_id VARCHAR(64) NULL,
  ADD UNIQUE KEY uk_users_external (external_id);

CREATE TABLE IF NOT EXISTS integration_sync_batches (
  batch_id VARCHAR(64) NOT NULL,
  mode VARCHAR(8) NOT NULL,
  payload_sha256 CHAR(64) NOT NULL,
  org_count INT NOT NULL DEFAULT 0,
  user_count INT NOT NULL DEFAULT 0,
  status VARCHAR(16) NOT NULL,
  result_json LONGTEXT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  applied_at DATETIME(3) NULL,
  PRIMARY KEY (batch_id),
  KEY idx_sync_status_created (status, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS integration_menu_mappings (
  menu_code VARCHAR(64) NOT NULL,
  platform_code VARCHAR(128) NOT NULL,
  parent_code VARCHAR(64) NOT NULL DEFAULT '',
  sort INT NOT NULL DEFAULT 0,
  permission VARCHAR(64) NOT NULL DEFAULT '',
  visible TINYINT(1) NOT NULL DEFAULT 1,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (menu_code),
  UNIQUE KEY uk_menu_platform (platform_code),
  KEY idx_menu_parent_sort (parent_code, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Idempotent backfill so D-01 (SSO before sync) and the D-03 fixture can
-- adopt the seeded accounts instead of duplicating them.
UPDATE users SET external_id = 'platform-uid-0001' WHERE username = 'admin' AND external_id IS NULL;
UPDATE users SET external_id = 'platform-uid-0002' WHERE username = 'mgr-a' AND external_id IS NULL;
UPDATE users SET external_id = 'platform-uid-0003' WHERE username = 'mgr-b' AND external_id IS NULL;
UPDATE users SET external_id = 'platform-uid-0004' WHERE username = 'operator' AND external_id IS NULL;
UPDATE users SET external_id = 'platform-uid-0005' WHERE username = 'maint' AND external_id IS NULL;
UPDATE users SET external_id = 'platform-uid-0006' WHERE username = 'viewer' AND external_id IS NULL;

UPDATE org_nodes SET external_id = 'platform-org-0001' WHERE code = 'HQ' AND external_id IS NULL;
UPDATE org_nodes SET external_id = 'platform-org-0002' WHERE code = 'EAST' AND external_id IS NULL;
UPDATE org_nodes SET external_id = 'platform-org-0003' WHERE code = 'SOUTH' AND external_id IS NULL;
UPDATE org_nodes SET external_id = 'platform-org-0004' WHERE code = 'EAST-WS1' AND external_id IS NULL;
