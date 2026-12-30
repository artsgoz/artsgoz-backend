-- Migration: 0014_add_article_category_items.up.sql
-- Description: Add missing articles.category_items column and allow 'pending' in article_status enum to match internal/article/model.go.

-- Nullable because GORM inserts NULL when Article.CategoryItems is nil.
ALTER TABLE articles
    ADD COLUMN IF NOT EXISTS category_items TEXT DEFAULT '[]';

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'article_status') THEN
        ALTER TYPE article_status ADD VALUE IF NOT EXISTS 'pending';
    END IF;
END$$;
