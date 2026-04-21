package router

import (
	"github.com/gin-gonic/gin"
	"remconnect/delivery/controller"
)

func Setup(
	r *gin.Engine,
	assessCtrl *controller.AssessmentController,
	enrollCtrl *controller.EnrollmentController,
	certCtrl *controller.CertificateController,
	candCtrl *controller.CandidateController,
) {
	// ── Ops dashboard ─────────────────────────────────────────────────────────
	r.GET("/", candCtrl.Dashboard)

	// ── Candidates ────────────────────────────────────────────────────────────
	candidates := r.Group("/candidates")
	{
		candidates.GET("", candCtrl.List)
		candidates.GET("/:id/assessment-status", assessCtrl.Status)
		candidates.GET("/:id/enrollments", enrollCtrl.GetCandidateEnrollments)
		candidates.GET("/:id/timeline", candCtrl.Timeline)
	}

	// ── Assessments ───────────────────────────────────────────────────────────
	assessments := r.Group("/assessments")
	{
		assessments.POST("/:id/start", assessCtrl.Start)
		assessments.POST("/:id/submit", assessCtrl.Submit)
	}

	// ── Tracks ────────────────────────────────────────────────────────────────
	tracks := r.Group("/tracks")
	{
		tracks.GET("/:id", enrollCtrl.GetTrack)
		tracks.POST("/:id/enroll", enrollCtrl.Enroll)
	}

	// ── Enrollments ───────────────────────────────────────────────────────────
	r.POST("/enrollments/:id/courses/:courseId/complete", enrollCtrl.CompleteCourse)

	// ── Public certificate verification ───────────────────────────────────────
	r.GET("/verify/:certificateId", certCtrl.Verify)
}
