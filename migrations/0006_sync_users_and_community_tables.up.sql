-- Migration: 0006_sync_users_and_community_tables.up.sql
-- Description: Align users schema with Firebase Auth + student/PDPA fields and create baseline community/comment/traffic tables.

-- ============================================================================
-- 1. SYNC USERS TABLE
-- ============================================================================
ALTER TABLE users ALTER COLUMN password_hash SET DEFAULT '';
ALTER TABLE users ALTER COLUMN created_at SET DEFAULT NOW();

ALTER TABLE users ADD COLUMN IF NOT EXISTS firebase_uid VARCHAR(128);
ALTER TABLE users ADD COLUMN IF NOT EXISTS username VARCHAR(100);
ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(50) NOT NULL DEFAULT 'member';
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url VARCHAR(512) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS full_name VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS nickname VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone VARCHAR(30) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS student_id VARCHAR(20);
ALTER TABLE users ADD COLUMN IF NOT EXISTS curriculum_id UUID;
ALTER TABLE users ADD COLUMN IF NOT EXISTS minor_department_id UUID;
ALTER TABLE users ADD COLUMN IF NOT EXISTS pdpa_agreed BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS pdpa_agreed_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS pdpa_version VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE users SET username = id::text WHERE username IS NULL OR username = '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_firebase_uid
    ON users(firebase_uid)
    WHERE firebase_uid IS NOT NULL AND firebase_uid <> '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users(username);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_student_id
    ON users(student_id)
    WHERE student_id IS NOT NULL AND student_id <> '';

-- ============================================================================
-- 2. COMMUNITY TABLES (FAQS, CONTACTS, REVIEWS)
-- ============================================================================
CREATE TABLE IF NOT EXISTS faqs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question   TEXT NOT NULL,
    answer     TEXT NOT NULL,
    tags       JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE faqs ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE faqs ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX IF NOT EXISTS idx_faqs_sort_order ON faqs(sort_order, id);
CREATE INDEX IF NOT EXISTS idx_faqs_is_active ON faqs(is_active);

CREATE TABLE IF NOT EXISTS contact_submissions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    student_id VARCHAR(30) NOT NULL DEFAULT '',
    email      VARCHAR(255) NOT NULL,
    category   VARCHAR(100) NOT NULL,
    message    TEXT NOT NULL,
    status     VARCHAR(30) NOT NULL DEFAULT 'pending',
    reply      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_contact_submissions_status ON contact_submissions(status);
CREATE INDEX IF NOT EXISTS idx_contact_submissions_created_at ON contact_submissions(created_at DESC);

CREATE TABLE IF NOT EXISTS reviews (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company    VARCHAR(255) NOT NULL,
    role       VARCHAR(255) NOT NULL,
    content    TEXT NOT NULL,
    author     VARCHAR(255) NOT NULL DEFAULT '',
    date       VARCHAR(20) NOT NULL DEFAULT '',
    status     VARCHAR(30) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reviews_status ON reviews(status);
CREATE INDEX IF NOT EXISTS idx_reviews_created_at ON reviews(created_at DESC);

-- ============================================================================
-- 3. COMMENTS & TRAFFIC RECORDS (ALIGN WITH EXISTING GORM MODELS)
-- ============================================================================
CREATE TABLE IF NOT EXISTS comments (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status        VARCHAR(30) NOT NULL DEFAULT 'approved',
    article_id    VARCHAR(255) NOT NULL,
    article_title VARCHAR(500) NOT NULL DEFAULT '',
    author_id     VARCHAR(255) NOT NULL DEFAULT '',
    author_name   VARCHAR(255) NOT NULL,
    author_avatar TEXT NOT NULL DEFAULT '',
    content       TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_comments_article_id ON comments(article_id);
CREATE INDEX IF NOT EXISTS idx_comments_status ON comments(status);

CREATE TABLE IF NOT EXISTS traffic_records (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_id VARCHAR(255) NOT NULL DEFAULT '',
    source     VARCHAR(50) NOT NULL DEFAULT 'direct',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_traffic_records_source ON traffic_records(source);
CREATE INDEX IF NOT EXISTS idx_traffic_records_created_at ON traffic_records(created_at DESC);
