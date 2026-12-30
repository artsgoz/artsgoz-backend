-- Migration: 0014_add_article_category_items.down.sql
-- Note: PostgreSQL does not support dropping an enum value ('pending') from article_status in place.
ALTER TABLE articles
    DROP COLUMN IF EXISTS category_items;
