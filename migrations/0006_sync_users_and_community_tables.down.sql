-- Migration: 0006_sync_users_and_community_tables.down.sql
DROP TABLE IF EXISTS traffic_records;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS reviews;
DROP TABLE IF EXISTS contact_submissions;
DROP TABLE IF EXISTS faqs;

DROP INDEX IF EXISTS idx_users_student_id;
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_firebase_uid;

ALTER TABLE users DROP COLUMN IF EXISTS updated_at;
ALTER TABLE users DROP COLUMN IF EXISTS pdpa_version;
ALTER TABLE users DROP COLUMN IF EXISTS pdpa_agreed_at;
ALTER TABLE users DROP COLUMN IF EXISTS pdpa_agreed;
ALTER TABLE users DROP COLUMN IF EXISTS minor_department_id;
ALTER TABLE users DROP COLUMN IF EXISTS curriculum_id;
ALTER TABLE users DROP COLUMN IF EXISTS student_id;
ALTER TABLE users DROP COLUMN IF EXISTS phone;
ALTER TABLE users DROP COLUMN IF EXISTS nickname;
ALTER TABLE users DROP COLUMN IF EXISTS full_name;
ALTER TABLE users DROP COLUMN IF EXISTS avatar_url;
ALTER TABLE users DROP COLUMN IF EXISTS role;
ALTER TABLE users DROP COLUMN IF EXISTS username;
ALTER TABLE users DROP COLUMN IF EXISTS firebase_uid;
