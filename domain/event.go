package domain

import (
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventAssessmentStarted   EventType = "assessment_started"
	EventAssessmentSubmitted EventType = "assessment_submitted"
	EventCooldownStarted     EventType = "cooldown_started"
	EventEnrollmentAttempted EventType = "enrollment_attempted"
	EventEnrollmentCreated   EventType = "enrollment_created"
	EventCourseCompleted     EventType = "course_completed"
	EventTrackCompleted      EventType = "track_completed"
	EventCertificateIssued   EventType = "certificate_issued"
	EventStatusChanged       EventType = "status_changed"
)

type Event struct {
	ID          uuid.UUID      `json:"id"`
	EventType   EventType      `json:"event_type"`
	CandidateID uuid.UUID      `json:"candidate_id"`
	OccurredAt  time.Time      `json:"occurred_at"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}
