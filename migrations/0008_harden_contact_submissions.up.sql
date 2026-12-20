-- Migration: 0008_harden_contact_submissions.up.sql
-- Description: Add optional user_id, admin audit/workflow fields, soft-delete, and check constraints to contact_submissions.

ALTER TABLE contact_submissions ADD COLUMN IF NOT EXISTS user_id UUID;
ALTER TABLE contact_submissions ADD COLUMN IF NOT EXISTS admin_note TEXT NOT NULL DEFAULT '';
ALTER TABLE contact_submissions ADD COLUMN IF NOT EXISTS handled_by UUID;
ALTER TABLE contact_submissions ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMPTZ;
ALTER TABLE contact_submissions ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- Normalize any pre-existing values before adding CHECK constraints.
UPDATE contact_submissions
SET category = CASE LOWER(TRIM(category))
    WHEN 'general' THEN 'general'
    WHEN 'ทั่วไป' THEN 'general'
    WHEN 'registration' THEN 'registration'
    WHEN 'ลงทะเบียนเรียน' THEN 'registration'
    WHEN 'academic_tracker' THEN 'academic_tracker'
    WHEN 'tracker' THEN 'academic_tracker'
    WHEN 'academic tracker' THEN 'academic_tracker'
    WHEN 'website' THEN 'website'
    WHEN 'เกี่ยวกับเว็บไซต์' THEN 'website'
    ELSE 'other'
END;

UPDATE contact_submissions
SET status = 'pending'
WHERE status NOT IN ('pending', 'in_progress', 'replied', 'resolved', 'closed');

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_contact_submissions_category'
    ) THEN
        ALTER TABLE contact_submissions
            ADD CONSTRAINT chk_contact_submissions_category
            CHECK (category IN ('general', 'registration', 'academic_tracker', 'website', 'other'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_contact_submissions_status'
    ) THEN
        ALTER TABLE contact_submissions
            ADD CONSTRAINT chk_contact_submissions_status
            CHECK (status IN ('pending', 'in_progress', 'replied', 'resolved', 'closed'));
    END IF;
END$$;

CREATE INDEX IF NOT EXISTS idx_contact_submissions_active_status_category
    ON contact_submissions (status, category, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_contact_submissions_deleted_at
    ON contact_submissions (deleted_at);
