package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"remconnect/domain"
)

type CandidateController struct {
	candidateUsecase domain.CandidateUsecase
}

func NewCandidateController(cu domain.CandidateUsecase) *CandidateController {
	return &CandidateController{candidateUsecase: cu}
}

// GET / — ops dashboard (HTML)
func (c *CandidateController) Dashboard(ctx *gin.Context) {
	candidates, err := c.candidateUsecase.GetAll(ctx.Request.Context())
	if err != nil {
		ctx.HTML(http.StatusInternalServerError, "dashboard.html", gin.H{"error": err.Error()})
		return
	}
	ctx.HTML(http.StatusOK, "dashboard.html", gin.H{"candidates": candidates})
}

// GET /candidates — JSON list (design addition, powers dashboard data layer)
func (c *CandidateController) List(ctx *gin.Context) {
	candidates, err := c.candidateUsecase.GetAll(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResp("fetch_failed", err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, candidates)
}

// GET /candidates/:id/timeline
func (c *CandidateController) Timeline(ctx *gin.Context) {
	candidateID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errResp("invalid_candidate_id"))
		return
	}

	events, err := c.candidateUsecase.GetTimeline(ctx.Request.Context(), candidateID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errResp("fetch_failed", err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"candidate_id": candidateID, "events": events})
}
