package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"remconnect/domain"
)

type CertificateController struct {
	certUsecase domain.CertificateUsecase
}

func NewCertificateController(cu domain.CertificateUsecase) *CertificateController {
	return &CertificateController{certUsecase: cu}
}

// GET /verify/:certificateId — public, no auth
func (c *CertificateController) Verify(ctx *gin.Context) {
	certID, err := uuid.Parse(ctx.Param("certificateId"))
	if err != nil {
		ctx.HTML(http.StatusBadRequest, "verify.html", gin.H{
			"valid":   false,
			"message": "Invalid certificate ID format.",
		})
		return
	}

	result, err := c.certUsecase.Verify(ctx.Request.Context(), certID)
	if err != nil || !result.Valid {
		ctx.HTML(http.StatusNotFound, "verify.html", gin.H{
			"valid":   false,
			"message": "Certificate not found or has been revoked.",
		})
		return
	}

	ctx.HTML(http.StatusOK, "verify.html", gin.H{
		"valid":          true,
		"candidate_name": result.CandidateName,
		"track_title":    result.TrackTitle,
		"issued_at":      result.Certificate.IssuedAt.Format("January 2, 2006"),
		"cert_id":        result.Certificate.ID.String(),
		"issuer":         result.Issuer,
	})
}
