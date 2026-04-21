package domain

import (
	"time"

	"github.com/google/uuid"
)

type CandidateStatus string

const (
	StatusApplied                  CandidateStatus = "applied"
	StatusAssessmentPending        CandidateStatus = "assessment_pending"
	StatusAssessmentFailedCooldown CandidateStatus = "assessment_failed_cooldown"
	StatusInTraining               CandidateStatus = "in_training"
	StatusCertified                CandidateStatus = "certified"
	StatusRejected                 CandidateStatus = "rejected"
)

type Candidate struct {
	ID            uuid.UUID       `json:"id"`
	Name          string          `json:"name"`
	Status        CandidateStatus `json:"status"`
	CooldownUntil *time.Time      `json:"cooldown_until,omitempty"`
}
