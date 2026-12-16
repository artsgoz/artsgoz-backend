-- Migration: 0014_fix_article_status_and_meta_description.down.sql
-- Note: PostgreSQL does not support removing a single value from an ENUM type in-place.
-- Truncate meta_description safely only if reverting back to VARCHAR(300).

ALTER TABLE articles ALTER COLUMN meta_description TYPE VARCHAR(300) USING LEFT(meta_description, 300);
