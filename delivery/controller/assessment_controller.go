package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"remconnect/domain"
	"remconnect/usecase"
)

type AssessmentController struct {
	assessmentUsecase domain.AssessmentUsecase
}

func NewAssessmentController(au domain.AssessmentUsecase) *AssessmentController {
	return &AssessmentController{assessmentUsecase: au}
}

// POST /assessments/:id/start
func (c *AssessmentController) Start(ctx *gin.Context) {
	assessmentID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_assessment_id"))
		return
	}

	var req StartAssessmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_request", err.Error()))
		return
	}

	result, err := c.assessmentUsecase.StartAssessment(ctx.Request.Context(), assessmentID, req.CandidateID)
	if err != nil {
		if errors.Is(err, usecase.ErrCooldownActive) {
			ctx.JSON(http.StatusTooManyRequests, errResp("cooldown_active", err.Error()))
			return
		}
		ctx.JSON(http.StatusBadRequest, errResp("start_failed", err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /assessments/:id/submit
func (c *AssessmentController) Submit(ctx *gin.Context) {
	assessmentID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_assessment_id"))
		return
	}

	var req SubmitAssessmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_request", err.Error()))
		return
	}

	result, err := c.assessmentUsecase.SubmitAssessment(
		ctx.Request.Context(),
		assessmentID, req.CandidateID, req.AttemptID, req.Answers,
	)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrCooldownActive):
			ctx.JSON(http.StatusTooManyRequests, errResp("cooldown_active", err.Error()))
		case errors.Is(err, usecase.ErrAttemptExpired):
			ctx.JSON(http.StatusBadRequest, errResp("attempt_expired", "Time limit exceeded"))
		case errors.Is(err, usecase.ErrAlreadySubmitted):
			ctx.JSON(http.StatusConflict, errResp("already_submitted"))
		default:
			ctx.JSON(http.StatusBadRequest, errResp("submit_failed", err.Error()))
		}
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /candidates/:id/assessment-status
func (c *AssessmentController) Status(ctx *gin.Context) {
	candidateID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_candidate_id"))
		return
	}

	result, err := c.assessmentUsecase.GetAssessmentStatus(ctx.Request.Context(), candidateID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, errResp("not_found", err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, result)
}
