-- Migration: 0014_create_yellow_cards.up.sql
-- Description: Create yellow/blue card process & approval tables (yellow_card_requests, yellow_card_logs) and link advisor accounts via users.professor_id.

ALTER TABLE users ADD COLUMN IF NOT EXISTS professor_id UUID;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_users_professor_id') THEN
        ALTER TABLE users
            ADD CONSTRAINT fk_users_professor_id
            FOREIGN KEY (professor_id) REFERENCES professors(id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_professor_id ON users(professor_id);

CREATE TABLE IF NOT EXISTS yellow_card_requests (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_no               BIGSERIAL NOT NULL UNIQUE,
    card_type                VARCHAR(20) NOT NULL DEFAULT 'yellow'
                             CHECK (card_type IN ('yellow', 'blue')),
    revision_no              INT NOT NULL DEFAULT 1
                             CHECK (revision_no >= 1),
    user_id                  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    curriculum_id            UUID REFERENCES curricula(id) ON DELETE SET NULL,
    minor_department_id      UUID REFERENCES departments(id) ON DELETE SET NULL,
    advisor_id               UUID REFERENCES professors(id) ON DELETE SET NULL,
    student_snapshot         JSONB NOT NULL DEFAULT '{}'::jsonb,
    subjects_snapshot        JSONB NOT NULL DEFAULT '[]'::jsonb,
    gpa_records              JSONB NOT NULL DEFAULT '[]'::jsonb,
    status                   VARCHAR(30) NOT NULL DEFAULT 'draft'
                             CHECK (status IN ('draft', 'pending', 'rejected', 'approved', 'advisor_approved')),
    rejection_tags           JSONB NOT NULL DEFAULT '[]'::jsonb,
    rejection_note           TEXT NOT NULL DEFAULT '',
    reviewed_by              UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_by_name         VARCHAR(255) NOT NULL DEFAULT '',
    reviewed_at              TIMESTAMPTZ,
    advisor_approved_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    advisor_approved_by_name VARCHAR(255) NOT NULL DEFAULT '',
    advisor_approved_at      TIMESTAMPTZ,
    submitted_at             TIMESTAMPTZ,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_user_id ON yellow_card_requests(user_id);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_curriculum_id ON yellow_card_requests(curriculum_id);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_status ON yellow_card_requests(status);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_card_type ON yellow_card_requests(card_type);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_advisor_id ON yellow_card_requests(advisor_id);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_submitted_at ON yellow_card_requests(submitted_at DESC);
CREATE INDEX IF NOT EXISTS idx_yellow_card_requests_created_at ON yellow_card_requests(created_at DESC);

CREATE TABLE IF NOT EXISTS yellow_card_logs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id     UUID NOT NULL REFERENCES yellow_card_requests(id) ON DELETE CASCADE,
    request_no     BIGINT NOT NULL DEFAULT 0,
    revision_no    INT NOT NULL DEFAULT 1,
    actor_id       UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_name     VARCHAR(255) NOT NULL DEFAULT '',
    actor_role     VARCHAR(50) NOT NULL DEFAULT 'member',
    action         VARCHAR(50) NOT NULL
                   CHECK (action IN ('created', 'submitted', 'resubmitted', 'approved', 'reapproved', 'rejected', 'rejection_updated', 'advisor_approved')),
    from_status    VARCHAR(30) NOT NULL DEFAULT '',
    to_status      VARCHAR(30) NOT NULL DEFAULT '',
    rejection_tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    note           TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_yellow_card_logs_request_id ON yellow_card_logs(request_id);
CREATE INDEX IF NOT EXISTS idx_yellow_card_logs_created_at ON yellow_card_logs(created_at DESC);
