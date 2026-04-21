package domain

import "github.com/google/uuid"

type LearningTrack struct {
	ID                 uuid.UUID  `json:"id"`
	Title              string     `json:"title"`
	Description        string     `json:"description"`
	PrereqAssessmentID *uuid.UUID `json:"prereq_assessment_id,omitempty"`
	Courses            []Course   `json:"courses,omitempty"`
}

type Course struct {
	ID            uuid.UUID `json:"id"`
	TrackID       uuid.UUID `json:"track_id"`
	Title         string    `json:"title"`
	SequenceOrder int       `json:"sequence_order"`
}
