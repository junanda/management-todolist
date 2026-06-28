-- Initial schema: users and tasks.
-- gen_random_uuid() is built into PostgreSQL 13+ core (no extension needed).

CREATE TYPE task_status   AS ENUM ('not_started', 'in_progress', 'done');
CREATE TYPE task_priority AS ENUM ('low', 'mid', 'high');

CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          TEXT NOT NULL UNIQUE,
    password_hash  TEXT NOT NULL,
    name           VARCHAR(120) NOT NULL,
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE tasks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    date        DATE NOT NULL,
    status      task_status   NOT NULL DEFAULT 'not_started',
    priority    task_priority NOT NULL DEFAULT 'mid',
    tags        TEXT[]        NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Primary access pattern: a user's tasks on a date (or date range).
CREATE INDEX idx_tasks_user_date   ON tasks (user_id, date);
CREATE INDEX idx_tasks_user_status ON tasks (user_id, status);
