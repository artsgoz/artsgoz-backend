CREATE TABLE IF NOT EXISTS contact_submissions (
    id            UUID PRIMARY KEY,
    user_id       TEXT,
    name          TEXT NOT NULL,
    student_id    VARCHAR(10),
    email         TEXT NOT NULL,
    category      TEXT NOT NULL CHECK (category IN ('general', 'registration', 'academic_tracker', 'website', 'other')),
    message       TEXT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'resolved', 'archived')),
    admin_note    TEXT,
    reply_message TEXT,
    handled_by    TEXT,
    resolved_at   TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS contact_submissions_active_created_idx
    ON contact_submissions (created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS contact_submissions_status_category_idx
    ON contact_submissions (status, category, created_at DESC)
    WHERE deleted_at IS NULL;
