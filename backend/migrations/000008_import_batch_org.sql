-- P0-A 000008: attribute import batches to an organization for audit scope.
-- 000005 is append-only and already defines the rest of the batch table.
ALTER TABLE equipment_import_batches
  ADD COLUMN org_id BIGINT UNSIGNED NULL AFTER created_by,
  ADD KEY idx_import_batches_org (org_id);
