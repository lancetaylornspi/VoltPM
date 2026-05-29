-- VoltPM initial schema
-- Hierarchy: Portfolio → Program → Project → Work Package → Task

BEGIN;

-- ──────────────────────────────────────────────
-- Extensions
-- ──────────────────────────────────────────────
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";  -- fast ILIKE search

-- ──────────────────────────────────────────────
-- Portfolios
-- ──────────────────────────────────────────────
CREATE TABLE portfolios (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ──────────────────────────────────────────────
-- Programs (belong to a portfolio)
-- ──────────────────────────────────────────────
CREATE TABLE programs (
    id           BIGSERIAL PRIMARY KEY,
    portfolio_id BIGINT      NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    name         TEXT        NOT NULL,
    status       TEXT        NOT NULL DEFAULT 'active',
    budget_total NUMERIC(18,2) NOT NULL DEFAULT 0,
    budget_spent NUMERIC(18,2) NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_programs_portfolio ON programs(portfolio_id);

-- ──────────────────────────────────────────────
-- Projects
-- ──────────────────────────────────────────────
CREATE TYPE project_status AS ENUM (
    'planning', 'active', 'on_hold', 'completed', 'cancelled'
);

CREATE TABLE projects (
    id                BIGSERIAL PRIMARY KEY,
    program_id        BIGINT        REFERENCES programs(id) ON DELETE SET NULL,
    name              TEXT          NOT NULL,
    status            project_status NOT NULL DEFAULT 'planning',
    phase             TEXT          NOT NULL DEFAULT 'initiation',
    priority          INT           NOT NULL DEFAULT 3,   -- 1=critical, 5=low
    budget_planned    NUMERIC(18,2) NOT NULL DEFAULT 0,
    budget_actual     NUMERIC(18,2) NOT NULL DEFAULT 0,
    budget_forecast   NUMERIC(18,2) NOT NULL DEFAULT 0,
    schedule_variance NUMERIC(8,2)  NOT NULL DEFAULT 0,  -- days
    cost_variance     NUMERIC(18,2) NOT NULL DEFAULT 0,
    start_date        DATE,
    end_date          DATE,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_projects_program    ON projects(program_id);
CREATE INDEX idx_projects_status     ON projects(status);
CREATE INDEX idx_projects_priority   ON projects(priority);
CREATE INDEX idx_projects_name_trgm  ON projects USING gin(name gin_trgm_ops);

-- ──────────────────────────────────────────────
-- Project Health (RAG status — cached materialized values)
-- ──────────────────────────────────────────────
CREATE TYPE rag_status AS ENUM ('green', 'amber', 'red');

CREATE TABLE project_health (
    project_id   BIGINT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    schedule_rag rag_status NOT NULL DEFAULT 'green',
    budget_rag   rag_status NOT NULL DEFAULT 'green',
    scope_rag    rag_status NOT NULL DEFAULT 'green',
    overall_rag  rag_status NOT NULL DEFAULT 'green',
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ──────────────────────────────────────────────
-- Milestones
-- ──────────────────────────────────────────────
CREATE TABLE milestones (
    id           BIGSERIAL PRIMARY KEY,
    project_id   BIGINT      NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name         TEXT        NOT NULL,
    planned_date DATE,
    actual_date  DATE,
    status       rag_status  NOT NULL DEFAULT 'green',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_milestones_project ON milestones(project_id);

-- ──────────────────────────────────────────────
-- Work Packages
-- ──────────────────────────────────────────────
CREATE TYPE wp_status AS ENUM (
    'new', 'in_progress', 'blocked', 'done', 'cancelled'
);

CREATE TABLE work_packages (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT      NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    parent_id       BIGINT      REFERENCES work_packages(id) ON DELETE CASCADE,
    subject         TEXT        NOT NULL,
    type            TEXT        NOT NULL DEFAULT 'task',
    status          wp_status   NOT NULL DEFAULT 'new',
    assignee_id     TEXT,
    estimated_hours NUMERIC(8,2) NOT NULL DEFAULT 0,
    spent_hours     NUMERIC(8,2) NOT NULL DEFAULT 0,
    percent_done    INT          NOT NULL DEFAULT 0 CHECK (percent_done BETWEEN 0 AND 100),
    start_date      DATE,
    due_date        DATE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wp_project    ON work_packages(project_id);
CREATE INDEX idx_wp_parent     ON work_packages(parent_id);
CREATE INDEX idx_wp_assignee   ON work_packages(assignee_id);
CREATE INDEX idx_wp_status     ON work_packages(status);

-- ──────────────────────────────────────────────
-- Tasks (leaf-level, under work packages)
-- ──────────────────────────────────────────────
CREATE TABLE tasks (
    id              BIGSERIAL PRIMARY KEY,
    work_package_id BIGINT      NOT NULL REFERENCES work_packages(id) ON DELETE CASCADE,
    subject         TEXT        NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'open',
    assignee_id     TEXT,
    due_date        DATE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_wp       ON tasks(work_package_id);
CREATE INDEX idx_tasks_assignee ON tasks(assignee_id);

-- ──────────────────────────────────────────────
-- Resources / Allocations
-- ──────────────────────────────────────────────
CREATE TABLE resources (
    id                 BIGSERIAL PRIMARY KEY,
    user_id            TEXT        NOT NULL,
    project_id         BIGINT      NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    role               TEXT        NOT NULL DEFAULT 'member',
    allocation_percent INT         NOT NULL DEFAULT 100 CHECK (allocation_percent BETWEEN 0 AND 100),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, project_id)
);

CREATE INDEX idx_resources_project ON resources(project_id);
CREATE INDEX idx_resources_user    ON resources(user_id);

-- ──────────────────────────────────────────────
-- Audit log (lightweight change history)
-- ──────────────────────────────────────────────
CREATE TABLE audit_log (
    id          BIGSERIAL PRIMARY KEY,
    entity_type TEXT        NOT NULL,
    entity_id   BIGINT      NOT NULL,
    action      TEXT        NOT NULL,  -- created, updated, deleted
    changed_by  TEXT,
    changes     JSONB,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_entity ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_time   ON audit_log(occurred_at DESC);

-- ──────────────────────────────────────────────
-- Triggers: auto-update updated_at
-- ──────────────────────────────────────────────
CREATE OR REPLACE FUNCTION touch_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$;

DO $$
DECLARE t TEXT;
BEGIN
  FOREACH t IN ARRAY ARRAY['portfolios','programs','projects','work_packages','tasks','milestones'] LOOP
    EXECUTE format(
      'CREATE TRIGGER trg_%s_updated BEFORE UPDATE ON %s
       FOR EACH ROW EXECUTE FUNCTION touch_updated_at()', t, t);
  END LOOP;
END;
$$;

COMMIT;
