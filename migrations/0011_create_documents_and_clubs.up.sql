-- Migration: 0011_create_documents_and_clubs.up.sql
-- Description: Create student documents/forms (+ bookmarks) and faculty clubs tables.

CREATE TABLE IF NOT EXISTS documents (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(500) NOT NULL,
    details    TEXT NOT NULL DEFAULT '',
    category   VARCHAR(100) NOT NULL DEFAULT 'others',
    status     VARCHAR(20) NOT NULL DEFAULT 'none'
               CHECK (status IN ('failed', 'pending', 'neutral', 'none')),
    file_url   TEXT NOT NULL,
    file_name  VARCHAR(255) NOT NULL DEFAULT '',
    file_size  BIGINT NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_documents_category ON documents(category);
CREATE INDEX IF NOT EXISTS idx_documents_is_active ON documents(is_active);
CREATE INDEX IF NOT EXISTS idx_documents_created_at ON documents(created_at DESC);

CREATE TABLE IF NOT EXISTS document_bookmarks (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_id UUID NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, document_id)
);

CREATE INDEX IF NOT EXISTS idx_document_bookmarks_user_id ON document_bookmarks(user_id);

CREATE TABLE IF NOT EXISTS clubs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            VARCHAR(100) NOT NULL UNIQUE,
    name            VARCHAR(255) NOT NULL,
    category        VARCHAR(100) NOT NULL DEFAULT 'ทั่วไป',
    description     TEXT NOT NULL DEFAULT '',
    about_text      TEXT NOT NULL DEFAULT '',
    activities_text TEXT NOT NULL DEFAULT '',
    image_url       TEXT NOT NULL DEFAULT '',
    instagram       VARCHAR(255) NOT NULL DEFAULT '',
    facebook        TEXT NOT NULL DEFAULT '',
    tiktok          TEXT NOT NULL DEFAULT '',
    email           VARCHAR(255) NOT NULL DEFAULT '',
    phone           VARCHAR(50) NOT NULL DEFAULT '',
    building        VARCHAR(255) NOT NULL DEFAULT '',
    gallery_images  JSONB NOT NULL DEFAULT '[]'::jsonb,
    activities      JSONB NOT NULL DEFAULT '[]'::jsonb,
    achievements    JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order      INT NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_clubs_category ON clubs(category);
CREATE INDEX IF NOT EXISTS idx_clubs_is_active ON clubs(is_active);
CREATE INDEX IF NOT EXISTS idx_clubs_sort_order ON clubs(sort_order, name);
