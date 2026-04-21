package domain

import (
	"time"

	"github.com/google/uuid"
)

type Certificate struct {
	ID          uuid.UUID `json:"id"`
	CandidateID uuid.UUID `json:"candidate_id"`
	TrackID     uuid.UUID `json:"track_id"`
	IssuedAt    time.Time `json:"issued_at"`
}
