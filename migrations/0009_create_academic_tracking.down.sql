-- Migration: 0009_create_academic_tracking.down.sql
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_minor_department_id;
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_curriculum_id;

DROP TABLE IF EXISTS student_courses;
DROP TABLE IF EXISTS section_courses;
DROP TABLE IF EXISTS courses;
DROP TABLE IF EXISTS section_curricula;
DROP TABLE IF EXISTS curricula;
