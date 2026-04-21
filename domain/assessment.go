package domain

import (
	"time"

	"github.com/google/uuid"
)

type Assessment struct {
	ID               uuid.UUID `json:"id"`
	Title            string    `json:"title"`
	PassingThreshold float64   `json:"passing_threshold"`
	TimeLimitSeconds int       `json:"time_limit_seconds"`
}

type Question struct {
	ID            uuid.UUID `json:"id"`
	AssessmentID  uuid.UUID `json:"assessment_id"`
	Prompt        string    `json:"prompt"`
	Choices       []string  `json:"choices"`
	CorrectAnswer string    `json:"-"` // never exposed to client
	SequenceOrder int       `json:"sequence_order"`
}

type AssessmentAttempt struct {
	ID           uuid.UUID  `json:"id"`
	CandidateID  uuid.UUID  `json:"candidate_id"`
	AssessmentID uuid.UUID  `json:"assessment_id"`
	StartedAt    time.Time  `json:"started_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	SubmittedAt  *time.Time `json:"submitted_at,omitempty"`
	Score        *float64   `json:"score,omitempty"`
	Passed       *bool      `json:"passed,omitempty"`
}
