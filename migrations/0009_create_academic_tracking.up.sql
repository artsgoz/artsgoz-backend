-- Migration: 0009_create_academic_tracking.up.sql
-- Description: Create academic tracking tables adapted from team ER diagram (curricula, section_curricula, courses, section_courses, student_courses) without yellow form.

CREATE TABLE IF NOT EXISTS curricula (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code          VARCHAR(100) NOT NULL UNIQUE,
    name          VARCHAR(500) NOT NULL,
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    degree        VARCHAR(30) NOT NULL DEFAULT 'UNDERGRADUATE'
                  CHECK (degree IN ('UNDERGRADUATE', 'GRADUATE', 'PHD')),
    program_type  VARCHAR(30) NOT NULL DEFAULT 'NORMAL'
                  CHECK (program_type IN ('NORMAL', 'HONORS')),
    track_type    VARCHAR(30) NOT NULL DEFAULT 'SINGLE_MAJOR'
                  CHECK (track_type IN ('SINGLE_MAJOR', 'MAJOR_MINOR', 'MINOR')),
    active_year   VARCHAR(10) NOT NULL,
    due_year      VARCHAR(10) NOT NULL DEFAULT '',
    total_credits INT NOT NULL DEFAULT 135,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_curricula_department_id ON curricula(department_id);
CREATE INDEX IF NOT EXISTS idx_curricula_active_year ON curricula(active_year);
CREATE INDEX IF NOT EXISTS idx_curricula_is_active ON curricula(is_active);

CREATE TABLE IF NOT EXISTS section_curricula (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    curriculum_id    UUID NOT NULL REFERENCES curricula(id) ON DELETE CASCADE,
    section_type     VARCHAR(40) NOT NULL
                     CHECK (section_type IN ('BASIC', 'GENERAL', 'SPECIFIC_REQUIREMENT', 'SPECIALIZED', 'SURVEY', 'MINOR', 'FREE')),
    title            VARCHAR(255) NOT NULL,
    required_credits INT NOT NULL DEFAULT 0,
    sort_order       INT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (curriculum_id, section_type)
);

CREATE INDEX IF NOT EXISTS idx_section_curricula_curriculum_id ON section_curricula(curriculum_id);

CREATE TABLE IF NOT EXISTS courses (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_code        VARCHAR(20) NOT NULL,
    name               VARCHAR(500) NOT NULL,
    credit_count       NUMERIC(4,2) NOT NULL DEFAULT 3,
    department_id      UUID REFERENCES departments(id) ON DELETE SET NULL,
    is_custom          BOOLEAN NOT NULL DEFAULT FALSE,
    created_by_user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_courses_standard_code
    ON courses(course_code)
    WHERE is_custom = FALSE;

CREATE INDEX IF NOT EXISTS idx_courses_created_by_user_id ON courses(created_by_user_id);

CREATE TABLE IF NOT EXISTS section_courses (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_curriculum_id UUID NOT NULL REFERENCES section_curricula(id) ON DELETE CASCADE,
    course_id             UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    recommended_semester  INT NOT NULL DEFAULT 1,
    group_name            VARCHAR(255) NOT NULL DEFAULT '',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (section_curriculum_id, course_id)
);

CREATE INDEX IF NOT EXISTS idx_section_courses_section_curriculum_id ON section_courses(section_curriculum_id);
CREATE INDEX IF NOT EXISTS idx_section_courses_course_id ON section_courses(course_id);

CREATE TABLE IF NOT EXISTS student_courses (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id             UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    section_curriculum_id UUID REFERENCES section_curricula(id) ON DELETE SET NULL,
    semester              INT NOT NULL DEFAULT 1,
    grade                 VARCHAR(10) NOT NULL DEFAULT '',
    completed             BOOLEAN NOT NULL DEFAULT FALSE,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, course_id)
);

CREATE INDEX IF NOT EXISTS idx_student_courses_user_id ON student_courses(user_id);

ALTER TABLE users ADD COLUMN IF NOT EXISTS curriculum_id UUID;
ALTER TABLE users ADD COLUMN IF NOT EXISTS minor_department_id UUID;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_users_curriculum_id') THEN
        ALTER TABLE users
            ADD CONSTRAINT fk_users_curriculum_id
            FOREIGN KEY (curriculum_id) REFERENCES curricula(id) ON DELETE SET NULL;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_users_minor_department_id') THEN
        ALTER TABLE users
            ADD CONSTRAINT fk_users_minor_department_id
            FOREIGN KEY (minor_department_id) REFERENCES departments(id) ON DELETE SET NULL;
    END IF;
END $$;
