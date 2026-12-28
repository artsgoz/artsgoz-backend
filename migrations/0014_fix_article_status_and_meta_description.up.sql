-- Migration: 0014_fix_article_status_and_meta_description.up.sql
-- Description: Align article_status enum with model.StatusPending and widen meta_description to TEXT.

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'article_status') THEN
        ALTER TYPE article_status ADD VALUE IF NOT EXISTS 'pending';
    END IF;
END$$;

ALTER TABLE articles ALTER COLUMN meta_description TYPE TEXT;
