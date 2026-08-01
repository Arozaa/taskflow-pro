-- Enable UUID generation extension.
-- uuid_generate_v4() is provided by this extension; alternatively
-- we use gen_random_uuid() which is built into Postgres 13+.
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- =====================================================================
-- USERS
-- =====================================================================
CREATE TYPE platform_role AS ENUM ('admin', 'user');

CREATE TABLE users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email         VARCHAR(255) NOT NULL UNIQUE,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    full_name     VARCHAR(100) NOT NULL,
    avatar_url    TEXT,
    is_verified   BOOLEAN      NOT NULL DEFAULT FALSE,
    platform_role platform_role NOT NULL DEFAULT 'user',
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

-- Partial index: only index non-deleted users for lookups.
-- This is more efficient than a full index when soft deletes are used.
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_username ON users(username) WHERE deleted_at IS NULL;

-- =====================================================================
-- REFRESH TOKENS
-- =====================================================================
CREATE TABLE refresh_tokens (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    is_revoked BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash) WHERE is_revoked = FALSE;

-- =====================================================================
-- WORKSPACES
-- =====================================================================
CREATE TYPE workspace_plan AS ENUM ('free', 'pro', 'enterprise');

CREATE TABLE workspaces (
    id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100)  NOT NULL,
    slug        VARCHAR(50)   NOT NULL UNIQUE,
    description TEXT,
    owner_id    UUID          NOT NULL REFERENCES users(id),
    plan        workspace_plan NOT NULL DEFAULT 'free',
    logo_url    TEXT,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_workspaces_owner_id ON workspaces(owner_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_workspaces_slug ON workspaces(slug) WHERE deleted_at IS NULL;

-- =====================================================================
-- WORKSPACE MEMBERS
-- =====================================================================
CREATE TYPE workspace_role AS ENUM ('owner', 'admin', 'member', 'viewer');

CREATE TABLE workspace_members (
    id           UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID           NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      UUID           NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role         workspace_role NOT NULL DEFAULT 'member',
    invited_by   UUID           REFERENCES users(id),
    joined_at    TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    -- A user can only have one membership per workspace.
    UNIQUE(workspace_id, user_id)
);

CREATE INDEX idx_workspace_members_workspace_id ON workspace_members(workspace_id);
CREATE INDEX idx_workspace_members_user_id ON workspace_members(user_id);

-- =====================================================================
-- PROJECTS
-- =====================================================================
CREATE TYPE project_status AS ENUM ('active', 'archived', 'on_hold');
CREATE TYPE project_visibility AS ENUM ('public', 'private');

CREATE TABLE projects (
    id           UUID               PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID               NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         VARCHAR(100)       NOT NULL,
    description  TEXT,
    status       project_status     NOT NULL DEFAULT 'active',
    visibility   project_visibility NOT NULL DEFAULT 'public',
    owner_id     UUID               NOT NULL REFERENCES users(id),
    due_date     TIMESTAMPTZ,
    created_at   TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);

CREATE INDEX idx_projects_workspace_id ON projects(workspace_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_projects_owner_id ON projects(owner_id) WHERE deleted_at IS NULL;
-- Full-text search index on project name for fast searching
CREATE INDEX idx_projects_name_search ON projects USING GIN(to_tsvector('english', name));

-- =====================================================================
-- PROJECT MEMBERS
-- =====================================================================
CREATE TYPE project_role AS ENUM ('manager', 'contributor', 'viewer');

CREATE TABLE project_members (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id    UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role       project_role NOT NULL DEFAULT 'contributor',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, user_id)
);

CREATE INDEX idx_project_members_project_id ON project_members(project_id);
CREATE INDEX idx_project_members_user_id ON project_members(user_id);

-- =====================================================================
-- LABELS
-- =====================================================================
CREATE TABLE labels (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         VARCHAR(50) NOT NULL,
    color        VARCHAR(7)  NOT NULL DEFAULT '#6B7280',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(workspace_id, name)
);

CREATE INDEX idx_labels_workspace_id ON labels(workspace_id);

-- =====================================================================
-- TASKS
-- =====================================================================
CREATE TYPE task_status AS ENUM ('backlog', 'todo', 'in_progress', 'in_review', 'done', 'cancelled');
CREATE TYPE task_priority AS ENUM ('none', 'low', 'medium', 'high', 'urgent');

CREATE TABLE tasks (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       UUID          NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title            VARCHAR(255)  NOT NULL,
    description      TEXT,
    status           task_status   NOT NULL DEFAULT 'backlog',
    priority         task_priority NOT NULL DEFAULT 'none',
    assignee_id      UUID          REFERENCES users(id) ON DELETE SET NULL,
    reporter_id      UUID          NOT NULL REFERENCES users(id),
    parent_task_id   UUID          REFERENCES tasks(id) ON DELETE CASCADE,
    -- Float position enables drag-and-drop reordering without renumbering.
    -- New tasks get position = max(sibling positions) + 1000
    position         FLOAT         NOT NULL DEFAULT 0,
    due_date         TIMESTAMPTZ,
    estimated_hours  DECIMAL(8,2),
    actual_hours     DECIMAL(8,2),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

CREATE INDEX idx_tasks_project_id ON tasks(project_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_assignee_id ON tasks(assignee_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_status ON tasks(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_parent_task_id ON tasks(parent_task_id) WHERE deleted_at IS NULL;
-- Composite index for the most common query: tasks in a project filtered by status
CREATE INDEX idx_tasks_project_status ON tasks(project_id, status) WHERE deleted_at IS NULL;
-- Full-text search on task title and description
CREATE INDEX idx_tasks_search ON tasks USING GIN(to_tsvector('english', title || ' ' || COALESCE(description, '')));

-- =====================================================================
-- TASK LABELS (many-to-many)
-- =====================================================================
CREATE TABLE task_labels (
    task_id    UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    label_id   UUID NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, label_id)
);

-- =====================================================================
-- COMMENTS
-- =====================================================================
CREATE TABLE comments (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id    UUID        NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    author_id  UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body       TEXT        NOT NULL,
    is_edited  BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_comments_task_id ON comments(task_id) WHERE deleted_at IS NULL;

-- =====================================================================
-- ATTACHMENTS
-- =====================================================================
CREATE TABLE attachments (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id     UUID         NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    uploader_id UUID         NOT NULL REFERENCES users(id),
    filename    VARCHAR(255) NOT NULL,
    storage_key TEXT         NOT NULL UNIQUE,
    mime_type   VARCHAR(100),
    size_bytes  BIGINT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_attachments_task_id ON attachments(task_id);

-- =====================================================================
-- TIME LOGS
-- =====================================================================
CREATE TABLE time_logs (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id          UUID        NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id          UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description      TEXT,
    logged_at        TIMESTAMPTZ NOT NULL,
    duration_minutes INTEGER     NOT NULL CHECK (duration_minutes > 0),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_time_logs_task_id ON time_logs(task_id);
CREATE INDEX idx_time_logs_user_id ON time_logs(user_id);

-- =====================================================================
-- ACTIVITY LOGS (Audit Trail)
-- =====================================================================
CREATE TABLE activity_logs (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    actor_id     UUID        NOT NULL REFERENCES users(id),
    entity_type  VARCHAR(50) NOT NULL,
    entity_id    UUID        NOT NULL,
    action       VARCHAR(50) NOT NULL,
    -- JSONB for flexible before/after change storage without schema changes
    changes      JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_activity_logs_workspace_id ON activity_logs(workspace_id);
CREATE INDEX idx_activity_logs_entity ON activity_logs(entity_type, entity_id);
CREATE INDEX idx_activity_logs_actor_id ON activity_logs(actor_id);

-- =====================================================================
-- NOTIFICATIONS
-- =====================================================================
CREATE TABLE notifications (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       VARCHAR(50) NOT NULL,
    payload    JSONB       NOT NULL DEFAULT '{}',
    is_read    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_unread ON notifications(user_id) WHERE is_read = FALSE;

-- =====================================================================
-- TRIGGER: auto-update updated_at on row modification
-- =====================================================================
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_workspaces_updated_at
    BEFORE UPDATE ON workspaces
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_projects_updated_at
    BEFORE UPDATE ON projects
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_tasks_updated_at
    BEFORE UPDATE ON tasks
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_comments_updated_at
    BEFORE UPDATE ON comments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at();
