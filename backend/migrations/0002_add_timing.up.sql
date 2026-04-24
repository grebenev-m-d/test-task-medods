ALTER TABLE tasks
    ADD COLUMN scheduling_rule        JSONB,
    ADD COLUMN scheduling_run_at      TIMESTAMPTZ,
    ADD COLUMN scheduling_deadline_at TIMESTAMPTZ,
    ADD COLUMN scheduling_duration    INT,
    ADD COLUMN next_run_at            TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_tasks_next_run_at ON tasks (next_run_at) WHERE next_run_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS task_occurrences (
    id           BIGSERIAL PRIMARY KEY,
    task_id      BIGINT      NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    scheduled_at TIMESTAMPTZ NOT NULL,
    deadline_at  TIMESTAMPTZ,
    status       TEXT        NOT NULL DEFAULT 'new',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (task_id, scheduled_at)
);