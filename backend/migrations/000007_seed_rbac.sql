-- P0-A 000007: five role codes. Passwords and users are injected at runtime
-- from PDM_SEED_PASSWORD and are never stored in migrations.
INSERT INTO roles (code, name, description) VALUES
  ('ADMIN', '管理员', '全部组织读写、恢复、审计、导入导出'),
  ('DEVICE_MANAGER', '设备管理员', '本组织闭包主数据 CRUD、导入导出、审计只读'),
  ('OPERATOR', '运行人员', '本组织闭包主数据只读、统计只读'),
  ('MAINTAINER', '检修人员', '本组织闭包主数据只读、统计只读'),
  ('VIEWER', '访客', '仅本组织只读')
ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description);
