-- Migration: 0014_create_yellow_cards.down.sql
DROP TABLE IF EXISTS yellow_card_logs;
DROP TABLE IF EXISTS yellow_card_requests;

DROP INDEX IF EXISTS idx_users_professor_id;
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_professor_id;
ALTER TABLE users DROP COLUMN IF EXISTS professor_id;
