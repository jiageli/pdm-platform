-- P0-B 000013: health deduction rule table and seed values. FAULT/HIDDEN are
-- seeded for P1; P0-B only produces THRESHOLD alarms and never invents
-- fault/hidden events.
CREATE TABLE IF NOT EXISTS health_rules (
  code VARCHAR(32) NOT NULL,
  delta INT NOT NULL,
  description VARCHAR(255) NOT NULL DEFAULT '',
  PRIMARY KEY (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO health_rules (code, delta, description) VALUES
  ('FAULT', -30, '故障扣 30 分'),
  ('HIDDEN', -15, '隐患扣 15 分'),
  ('WARNING', -3, '预警扣 3 分'),
  ('ALARM', -10, '告警扣 10 分'),
  ('CRITICAL', -15, '严重扣 15 分'),
  ('STOP', -20, '停机扣 20 分')
ON DUPLICATE KEY UPDATE delta = VALUES(delta), description = VALUES(description);
