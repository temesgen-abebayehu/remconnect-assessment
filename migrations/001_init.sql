-- migrations/001_init.sql

CREATE TYPE candidate_status AS ENUM (
    'applied',
    'assessment_pending',
    'assessment_failed_cooldown',
    'in_training',
    'certified',
    'rejected'
);

CREATE TABLE candidates (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT NOT NULL,
    status         candidate_status NOT NULL DEFAULT 'applied',
    cooldown_until TIMESTAMPTZ
);

CREATE TABLE assessments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title              TEXT NOT NULL,
    passing_threshold  NUMERIC(3,2) NOT NULL,
    time_limit_seconds INT NOT NULL
);

CREATE TABLE questions (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id  UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    prompt         TEXT NOT NULL,
    choices        JSONB NOT NULL,
    correct_answer TEXT NOT NULL,
    sequence_order INT NOT NULL DEFAULT 0
);

CREATE TABLE assessment_attempts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id  UUID NOT NULL REFERENCES candidates(id),
    assessment_id UUID NOT NULL REFERENCES assessments(id),
    started_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at    TIMESTAMPTZ NOT NULL,
    submitted_at  TIMESTAMPTZ,
    score         NUMERIC(5,4),
    passed        BOOLEAN
);

CREATE TABLE learning_tracks (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title                TEXT NOT NULL,
    description          TEXT,
    prereq_assessment_id UUID REFERENCES assessments(id)
);

CREATE TABLE courses (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id       UUID NOT NULL REFERENCES learning_tracks(id) ON DELETE CASCADE,
    title          TEXT NOT NULL,
    sequence_order INT NOT NULL
);

CREATE TABLE enrollments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES candidates(id),
    track_id     UUID NOT NULL REFERENCES learning_tracks(id),
    enrolled_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE(candidate_id, track_id)
);

CREATE TABLE course_completions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    enrollment_id UUID NOT NULL REFERENCES enrollments(id),
    course_id     UUID NOT NULL REFERENCES courses(id),
    completed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(enrollment_id, course_id)
);

CREATE TABLE certificates (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES candidates(id),
    track_id     UUID NOT NULL REFERENCES learning_tracks(id),
    issued_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type   TEXT NOT NULL,
    candidate_id UUID REFERENCES candidates(id),
    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata     JSONB
);

-- Indexes on hot query paths
CREATE INDEX idx_attempts_candidate   ON assessment_attempts(candidate_id);
CREATE INDEX idx_attempts_assessment  ON assessment_attempts(assessment_id);
CREATE INDEX idx_completions_enroll   ON course_completions(enrollment_id);
CREATE INDEX idx_events_candidate     ON events(candidate_id, occurred_at);
CREATE INDEX idx_enrollments_candidate ON enrollments(candidate_id);
CREATE INDEX idx_courses_track        ON courses(track_id, sequence_order);
