-- P1 000021: keep the original knowledge-base selection on user messages so
-- POST /ai/qa/messages/{id}/regenerate cannot silently widen to all KBs.
ALTER TABLE qa_messages
  ADD COLUMN knowledge_base_ids_json TEXT NULL AFTER feedback_reason;
