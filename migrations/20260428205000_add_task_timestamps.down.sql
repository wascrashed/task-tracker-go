DROP INDEX IF EXISTS idx_tasks_created_at_id_desc;

ALTER TABLE tasks
DROP COLUMN IF EXISTS updated_at,
DROP COLUMN IF EXISTS created_at;
