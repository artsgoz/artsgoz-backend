-- Migration: 0017_create_review_bookmarks_and_hidden_status.up.sql
-- Description: Add review_bookmarks table for user saved internship reviews and allow 'hidden' status on reviews.

CREATE TABLE IF NOT EXISTS review_bookmarks (
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    review_id  UUID NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, review_id)
);

CREATE INDEX IF NOT EXISTS idx_review_bookmarks_user_id ON review_bookmarks(user_id);

ALTER TABLE reviews DROP CONSTRAINT IF EXISTS chk_reviews_status;
ALTER TABLE reviews
    ADD CONSTRAINT chk_reviews_status
    CHECK (status IN ('pending', 'approved', 'rejected', 'hidden'));
