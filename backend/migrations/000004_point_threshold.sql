-- P0-A 000004: points and four-level thresholds
-- Generated columns keep active uniqueness while soft-deleted rows release the key.
CREATE TABLE IF NOT EXISTS points (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  equipment_id BIGINT UNSIGNED NOT NULL,
  point_code VARCHAR(64) NOT NULL,
  name VARCHAR(128) NOT NULL,
  sensor_id BIGINT UNSIGNED NOT NULL,
  param_code VARCHAR(64) NOT NULL,
  unit VARCHAR(32) NOT NULL DEFAULT '',
  speed_hz DECIMAL(8,3) NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'ENABLED',
  version INT NOT NULL DEFAULT 1,
  deleted_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  active_point_code VARCHAR(64) GENERATED ALWAYS AS (IF(deleted_at IS NULL, point_code, NULL)) STORED,
  active_sensor_id BIGINT UNSIGNED GENERATED ALWAYS AS (IF(deleted_at IS NULL, sensor_id, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uk_points_active_code (equipment_id, active_point_code),
  UNIQUE KEY uk_points_active_sensor (active_sensor_id),
  KEY idx_points_equipment (equipment_id),
  KEY idx_points_param_code (param_code),
  KEY idx_points_sensor (sensor_id),
  KEY idx_points_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS thresholds (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  point_id BIGINT UNSIGNED NOT NULL,
  level VARCHAR(16) NOT NULL,
  direction VARCHAR(16) NOT NULL,
  op VARCHAR(16) NOT NULL,
  value DOUBLE NOT NULL,
  value_high DOUBLE NULL,
  duration_points INT NOT NULL DEFAULT 1,
  enabled TINYINT(1) NOT NULL DEFAULT 1,
  version INT NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_thresholds_point_level (point_id, level),
  KEY idx_thresholds_point (point_id),
  CONSTRAINT chk_thresholds_duration CHECK (duration_points BETWEEN 1 AND 60)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
