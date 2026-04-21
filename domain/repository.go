package domain

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ─── Candidate ───────────────────────────────────────────────────────────────

type CandidateRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Candidate, error)
	GetAll(ctx context.Context) ([]Candidate, error)
	UpdateStatus(ctx context.Context, tx pgx.Tx, id uuid.UUID, status CandidateStatus, cooldownUntil interface{}) error
}

// ─── Assessment ──────────────────────────────────────────────────────────────

type AssessmentRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Assessment, error)
	GetQuestions(ctx context.Context, assessmentID uuid.UUID) ([]Question, error)
	CreateAttempt(ctx context.Context, attempt *AssessmentAttempt) (*AssessmentAttempt, error)
	GetAttemptByID(ctx context.Context, attemptID uuid.UUID) (*AssessmentAttempt, error)
	UpdateAttempt(ctx context.Context, attempt *AssessmentAttempt) error
	GetPassingAttempt(ctx context.Context, candidateID, assessmentID uuid.UUID) (*AssessmentAttempt, error)
	GetAttemptsByCandidate(ctx context.Context, candidateID uuid.UUID) ([]AssessmentAttempt, error)
}

// ─── Track ───────────────────────────────────────────────────────────────────

type TrackRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*LearningTrack, error)
	GetCourses(ctx context.Context, trackID uuid.UUID) ([]Course, error)
	GetCourseByID(ctx context.Context, courseID uuid.UUID) (*Course, error)
	CountCourses(ctx context.Context, trackID uuid.UUID) (int, error)
}

// ─── Enrollment ──────────────────────────────────────────────────────────────

type EnrollmentRepository interface {
	Create(ctx context.Context, tx pgx.Tx, enrollment *Enrollment) (*Enrollment, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Enrollment, error)
	GetByCandidateID(ctx context.Context, candidateID uuid.UUID) ([]Enrollment, error)
	SetCompletedAt(ctx context.Context, tx pgx.Tx, enrollmentID uuid.UUID) error
	CreateCourseCompletion(ctx context.Context, tx pgx.Tx, completion *CourseCompletion) (*CourseCompletion, error)
	CountCourseCompletions(ctx context.Context, tx pgx.Tx, enrollmentID uuid.UUID) (int, error)
	CountCourseCompletionsPool(ctx context.Context, enrollmentID uuid.UUID) (int, error)
	IsCourseCompleted(ctx context.Context, enrollmentID, courseID uuid.UUID) (bool, error)
}

// ─── Certificate ─────────────────────────────────────────────────────────────

type CertificateRepository interface {
	Create(ctx context.Context, tx pgx.Tx, cert *Certificate) (*Certificate, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Certificate, error)
}

// ─── Event ───────────────────────────────────────────────────────────────────

type EventRepository interface {
	Create(ctx context.Context, tx pgx.Tx, event *Event) error
	GetByCandidateID(ctx context.Context, candidateID uuid.UUID) ([]Event, error)
}
