-- Migration: 0010_create_internships_and_extend_reviews.down.sql
DROP INDEX IF EXISTS idx_reviews_internship_id;
DROP INDEX IF EXISTS idx_reviews_language_tag;

ALTER TABLE reviews DROP COLUMN IF EXISTS reject_reason;
ALTER TABLE reviews DROP COLUMN IF EXISTS logo_placeholder;
ALTER TABLE reviews DROP COLUMN IF EXISTS language_tag;
ALTER TABLE reviews DROP COLUMN IF EXISTS rating;
ALTER TABLE reviews DROP COLUMN IF EXISTS internship_id;
ALTER TABLE reviews DROP COLUMN IF EXISTS user_id;

DROP TABLE IF EXISTS internship_bookmarks;
DROP TABLE IF EXISTS internships;
