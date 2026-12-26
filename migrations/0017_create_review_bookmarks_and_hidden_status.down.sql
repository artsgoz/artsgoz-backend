-- Migration: 0017_create_review_bookmarks_and_hidden_status.down.sql
DROP TABLE IF EXISTS review_bookmarks;

UPDATE reviews SET status = 'rejected' WHERE status = 'hidden';
ALTER TABLE reviews DROP CONSTRAINT IF EXISTS chk_reviews_status;
ALTER TABLE reviews
    ADD CONSTRAINT chk_reviews_status
    CHECK (status IN ('pending', 'approved', 'rejected'));
