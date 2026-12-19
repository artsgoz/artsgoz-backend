-- Migration: 0008_harden_contact_submissions.down.sql
DROP INDEX IF EXISTS idx_contact_submissions_deleted_at;
DROP INDEX IF EXISTS idx_contact_submissions_active_status_category;

ALTER TABLE contact_submissions DROP CONSTRAINT IF EXISTS chk_contact_submissions_status;
ALTER TABLE contact_submissions DROP CONSTRAINT IF EXISTS chk_contact_submissions_category;

ALTER TABLE contact_submissions DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE contact_submissions DROP COLUMN IF EXISTS resolved_at;
ALTER TABLE contact_submissions DROP COLUMN IF EXISTS handled_by;
ALTER TABLE contact_submissions DROP COLUMN IF EXISTS admin_note;
ALTER TABLE contact_submissions DROP COLUMN IF EXISTS user_id;
