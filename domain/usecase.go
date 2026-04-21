package domain

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ─── Assessment Usecase ───────────────────────────────────────────────────────

type StartAssessmentResult struct {
	AttemptID uuid.UUID  `json:"attempt_id"`
	ExpiresAt string     `json:"expires_at"`
	Questions []Question `json:"questions"`
}

type SubmitAssessmentResult struct {
	Score   float64 `json:"score"`
	Passed  bool    `json:"passed"`
	Message string  `json:"message"`
}

type AssessmentStatusResult struct {
	Candidate *Candidate          `json:"candidate"`
	Attempts  []AssessmentAttempt `json:"attempts"`
}

type AssessmentUsecase interface {
	StartAssessment(ctx context.Context, assessmentID, candidateID uuid.UUID) (*StartAssessmentResult, error)
	SubmitAssessment(ctx context.Context, assessmentID, candidateID, attemptID uuid.UUID, answers map[string]string) (*SubmitAssessmentResult, error)
	GetAssessmentStatus(ctx context.Context, candidateID uuid.UUID) (*AssessmentStatusResult, error)
}

// ─── Enrollment Usecase ───────────────────────────────────────────────────────

type CourseCompletionResult struct {
	Completion  *CourseCompletion `json:"completion"`
	Certificate *Certificate      `json:"certificate,omitempty"`
	TrackDone   bool              `json:"track_done"`
}

type EnrollmentUsecase interface {
	EnrollCandidate(ctx context.Context, trackID, candidateID uuid.UUID) (*Enrollment, error)
	GetTrack(ctx context.Context, trackID uuid.UUID) (*LearningTrack, error)
	GetCandidateEnrollments(ctx context.Context, candidateID uuid.UUID) ([]Enrollment, error)
	CompleteCourse(ctx context.Context, enrollmentID, courseID uuid.UUID) (*CourseCompletionResult, error)
}

// ─── Certificate Usecase ─────────────────────────────────────────────────────

type VerifyResult struct {
	Valid         bool         `json:"valid"`
	Certificate   *Certificate `json:"certificate,omitempty"`
	CandidateName string       `json:"candidate_name,omitempty"`
	TrackTitle    string       `json:"track_title,omitempty"`
	Issuer        string       `json:"issuer,omitempty"`
}

type CertificateUsecase interface {
	// Issue runs inside an existing pgx.Tx — does NOT open its own transaction.
	Issue(ctx context.Context, tx pgx.Tx, candidateID, trackID uuid.UUID) (*Certificate, error)
	Verify(ctx context.Context, certID uuid.UUID) (*VerifyResult, error)
}

// ─── Candidate Usecase (design addition) ─────────────────────────────────────

type DashboardCandidate struct {
	Candidate     *Candidate         `json:"candidate"`
	LatestAttempt *AssessmentAttempt `json:"latest_attempt,omitempty"`
	Enrollments   []Enrollment       `json:"enrollments,omitempty"`
}

type CandidateUsecase interface {
	GetAll(ctx context.Context) ([]DashboardCandidate, error)
	GetTimeline(ctx context.Context, candidateID uuid.UUID) ([]Event, error)
}

// ─── Event Usecase ────────────────────────────────────────────────────────────

type EventUsecase interface {
	Log(ctx context.Context, tx pgx.Tx, eventType EventType, candidateID uuid.UUID, metadata map[string]any) error
	GetTimeline(ctx context.Context, candidateID uuid.UUID) ([]Event, error)
}
