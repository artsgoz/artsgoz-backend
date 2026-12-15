-- Migration: 0010_create_internships_and_extend_reviews.up.sql
-- Description: Create open internship listings + user bookmarks and extend internship reviews table.

CREATE TABLE IF NOT EXISTS internships (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company          VARCHAR(255) NOT NULL,
    position         VARCHAR(255) NOT NULL,
    detail           TEXT NOT NULL DEFAULT '',
    language_tag     VARCHAR(50) NOT NULL DEFAULT 'english',
    logo_placeholder VARCHAR(16) NOT NULL DEFAULT '',
    logo_url         TEXT NOT NULL DEFAULT '',
    location         VARCHAR(255) NOT NULL DEFAULT '',
    apply_url        TEXT NOT NULL DEFAULT '',
    deadline         DATE,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_internships_language_tag ON internships(language_tag);
CREATE INDEX IF NOT EXISTS idx_internships_is_active ON internships(is_active);
CREATE INDEX IF NOT EXISTS idx_internships_created_at ON internships(created_at DESC);

CREATE TABLE IF NOT EXISTS internship_bookmarks (
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    internship_id UUID NOT NULL REFERENCES internships(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, internship_id)
);

CREATE INDEX IF NOT EXISTS idx_internship_bookmarks_user_id ON internship_bookmarks(user_id);

ALTER TABLE reviews ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS internship_id UUID REFERENCES internships(id) ON DELETE SET NULL;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS rating INT NOT NULL DEFAULT 5;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS language_tag VARCHAR(50) NOT NULL DEFAULT 'english';
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS logo_placeholder VARCHAR(16) NOT NULL DEFAULT '';
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS reject_reason TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_reviews_language_tag ON reviews(language_tag);
CREATE INDEX IF NOT EXISTS idx_reviews_internship_id ON reviews(internship_id);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_reviews_rating') THEN
        ALTER TABLE reviews
            ADD CONSTRAINT chk_reviews_rating
            CHECK (rating BETWEEN 1 AND 5);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_reviews_status') THEN
        ALTER TABLE reviews
            ADD CONSTRAINT chk_reviews_status
            CHECK (status IN ('pending', 'approved', 'rejected'));
    END IF;
END $$;
