package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"remconnect/domain"
	"remconnect/usecase"
)

type EnrollmentController struct {
	enrollmentUsecase domain.EnrollmentUsecase
}

func NewEnrollmentController(eu domain.EnrollmentUsecase) *EnrollmentController {
	return &EnrollmentController{enrollmentUsecase: eu}
}

// GET /tracks/:id
func (c *EnrollmentController) GetTrack(ctx *gin.Context) {
	trackID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_track_id"))
		return
	}

	track, err := c.enrollmentUsecase.GetTrack(ctx.Request.Context(), trackID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, errResp("track_not_found", err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, track)
}

// POST /tracks/:id/enroll
func (c *EnrollmentController) Enroll(ctx *gin.Context) {
	trackID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_track_id"))
		return
	}

	var req EnrollRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_request", err.Error()))
		return
	}

	enrollment, err := c.enrollmentUsecase.EnrollCandidate(ctx.Request.Context(), trackID, req.CandidateID)
	if err != nil {
		if errors.Is(err, usecase.ErrPrereqNotMet) {
			ctx.JSON(http.StatusForbidden, errResp("prerequisite_not_met", err.Error()))
			return
		}
		ctx.JSON(http.StatusBadRequest, errResp("enrollment_failed", err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, enrollment)
}

// GET /candidates/:id/enrollments
func (c *EnrollmentController) GetCandidateEnrollments(ctx *gin.Context) {
	candidateID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_candidate_id"))
		return
	}

	enrollments, err := c.enrollmentUsecase.GetCandidateEnrollments(ctx.Request.Context(), candidateID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResp("fetch_failed", err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, enrollments)
}

// POST /enrollments/:id/courses/:courseId/complete
func (c *EnrollmentController) CompleteCourse(ctx *gin.Context) {
	enrollmentID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_enrollment_id"))
		return
	}

	courseID, err := uuid.Parse(ctx.Param("courseId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_course_id"))
		return
	}

	result, err := c.enrollmentUsecase.CompleteCourse(ctx.Request.Context(), enrollmentID, courseID)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrAlreadyCompleted):
			ctx.JSON(http.StatusConflict, errResp("already_completed"))
		case errors.Is(err, usecase.ErrCourseNotInTrack):
			ctx.JSON(http.StatusBadRequest, errResp("course_not_in_track"))
		default:
			ctx.JSON(http.StatusInternalServerError, errResp("completion_failed", err.Error()))
		}
		return
	}

	ctx.JSON(http.StatusOK, result)
}
