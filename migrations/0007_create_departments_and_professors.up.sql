-- Migration: 0007_create_departments_and_professors.up.sql
-- Description: Create departments (DeptSect) and professors tables aligned with team ER diagram and frontend directory.

CREATE TABLE IF NOT EXISTS departments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code         VARCHAR(64) NOT NULL UNIQUE,
    name         VARCHAR(255) NOT NULL UNIQUE,
    section      VARCHAR(30) NOT NULL DEFAULT 'GENERAL'
                 CHECK (section IN ('EAST', 'WEST', 'GENERAL', 'OTHERS')),
    website      TEXT NOT NULL DEFAULT '',
    facebook_url TEXT NOT NULL DEFAULT '',
    phone        VARCHAR(50) NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_departments_section ON departments(section);

CREATE TABLE IF NOT EXISTS professors (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name           VARCHAR(255) NOT NULL,
    abbreviation   VARCHAR(50) NOT NULL DEFAULT '',
    email          VARCHAR(255) NOT NULL DEFAULT '',
    department_id  UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    status         VARCHAR(100) NOT NULL DEFAULT 'พนักงานมหาวิทยาลัย',
    location       VARCHAR(255) NOT NULL DEFAULT '',
    achievements   JSONB NOT NULL DEFAULT '[]'::jsonb,
    qualifications JSONB NOT NULL DEFAULT '[]'::jsonb,
    courses        JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_professors_department_id ON professors(department_id);
CREATE INDEX IF NOT EXISTS idx_professors_status ON professors(status);
CREATE INDEX IF NOT EXISTS idx_professors_is_active ON professors(is_active);
CREATE INDEX IF NOT EXISTS idx_professors_name ON professors(name);
