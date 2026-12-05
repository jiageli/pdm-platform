-- P1 rework 000020: outbox lease so a crashed worker cannot strand a task.
-- Append-only: 000001..000019 are never edited.
ALTER TABLE ai_advice_tasks
  ADD COLUMN locked_until DATETIME(3) NULL,
  ADD COLUMN locked_by VARCHAR(96) NOT NULL DEFAULT '',
  ADD KEY idx_advice_task_lease (status, locked_until);
