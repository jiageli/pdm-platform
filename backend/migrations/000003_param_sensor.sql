-- P0-A 000003: parameter library, models and sensors
CREATE TABLE IF NOT EXISTS parameters (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  param_code VARCHAR(64) NOT NULL,
  name VARCHAR(128) NOT NULL,
  unit VARCHAR(32) NOT NULL,
  value_type VARCHAR(16) NOT NULL,
  range_min DOUBLE NULL,
  range_max DOUBLE NULL,
  `precision` TINYINT NULL,
  description VARCHAR(512) NOT NULL DEFAULT '',
  version INT NOT NULL DEFAULT 1,
  deleted_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_parameters_param_code (param_code),
  KEY idx_parameters_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS parameter_models (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  parameter_id BIGINT UNSIGNED NOT NULL,
  model_code VARCHAR(64) NOT NULL,
  model_name VARCHAR(128) NOT NULL DEFAULT '',
  PRIMARY KEY (id),
  UNIQUE KEY uk_parameter_models_param_model (parameter_id, model_code),
  KEY idx_parameter_models_model_code (model_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS sensors (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  sensor_sn VARCHAR(64) NOT NULL,
  type VARCHAR(32) NOT NULL,
  manufacturer VARCHAR(128) NOT NULL DEFAULT '',
  model VARCHAR(64) NOT NULL DEFAULT '',
  equipment_id BIGINT UNSIGNED NULL,
  install_position VARCHAR(128) NOT NULL DEFAULT '',
  status VARCHAR(16) NOT NULL DEFAULT 'ENABLED',
  version INT NOT NULL DEFAULT 1,
  deleted_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uk_sensors_sensor_sn (sensor_sn),
  KEY idx_sensors_equipment (equipment_id),
  KEY idx_sensors_deleted (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS sensor_params (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  sensor_id BIGINT UNSIGNED NOT NULL,
  param_code VARCHAR(64) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_sensor_params_sensor_param (sensor_id, param_code),
  KEY idx_sensor_params_param_code (param_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
