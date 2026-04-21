package controller

import "github.com/google/uuid"

// ─── Assessment ───────────────────────────────────────────────────────────────

type StartAssessmentRequest struct {
	CandidateID uuid.UUID `json:"candidate_id" binding:"required"`
}

type SubmitAssessmentRequest struct {
	CandidateID uuid.UUID         `json:"candidate_id" binding:"required"`
	AttemptID   uuid.UUID         `json:"attempt_id" binding:"required"`
	Answers     map[string]string `json:"answers" binding:"required"`
}

// ─── Enrollment ───────────────────────────────────────────────────────────────

type EnrollRequest struct {
	CandidateID uuid.UUID `json:"candidate_id" binding:"required"`
}

// ─── Error ────────────────────────────────────────────────────────────────────

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func errResp(err string, msg ...string) ErrorResponse {
	r := ErrorResponse{Error: err}
	if len(msg) > 0 {
		r.Message = msg[0]
	}
	return r
}
