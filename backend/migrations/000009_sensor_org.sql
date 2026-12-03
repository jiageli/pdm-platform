-- P0-A 000009: sensor ownership for data-scope SQL.
-- Bound sensors inherit their equipment organization; rows that cannot be
-- derived (pre-existing unbound sensors) stay NULL and are therefore
-- ADMIN-only until an administrator rebinds or reassigns them.
ALTER TABLE sensors
  ADD COLUMN org_id BIGINT UNSIGNED NULL AFTER equipment_id,
  ADD KEY idx_sensors_org (org_id);

UPDATE sensors s
JOIN equipments e ON e.id = s.equipment_id
SET s.org_id = e.org_id
WHERE s.org_id IS NULL;
