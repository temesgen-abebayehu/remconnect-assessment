package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

var (
	ErrPrereqNotMet     = errors.New("prerequisite assessment not passed")
	ErrAlreadyEnrolled  = errors.New("candidate already enrolled in this track")
	ErrCourseNotInTrack = errors.New("course does not belong to enrollment track")
	ErrAlreadyCompleted = errors.New("course already completed")
)

type enrollmentUsecase struct {
	enrollmentRepo domain.EnrollmentRepository
	trackRepo      domain.TrackRepository
	candidateRepo  domain.CandidateRepository
	assessmentRepo domain.AssessmentRepository
	certUsecase    domain.CertificateUsecase
	eventUsecase   domain.EventUsecase
	pool           *pgxpool.Pool
}

func NewEnrollmentUsecase(
	er domain.EnrollmentRepository,
	tr domain.TrackRepository,
	cr domain.CandidateRepository,
	ar domain.AssessmentRepository,
	cu domain.CertificateUsecase,
	eu domain.EventUsecase,
	pool *pgxpool.Pool,
) domain.EnrollmentUsecase {
	return &enrollmentUsecase{
		enrollmentRepo: er, trackRepo: tr, candidateRepo: cr,
		assessmentRepo: ar, certUsecase: cu, eventUsecase: eu, pool: pool,
	}
}

func (u *enrollmentUsecase) EnrollCandidate(ctx context.Context, trackID, candidateID uuid.UUID) (*domain.Enrollment, error) {
	track, err := u.trackRepo.GetByID(ctx, trackID)
	if err != nil {
		return nil, fmt.Errorf("track not found: %w", err)
	}
	candidate, err := u.candidateRepo.GetByID(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("candidate not found: %w", err)
	}

	// ── Enrollment gate ───────────────────────────────────────────────────────
	if track.PrereqAssessmentID != nil {
		passing, err := u.assessmentRepo.GetPassingAttempt(ctx, candidateID, *track.PrereqAssessmentID)
		if err != nil {
			return nil, fmt.Errorf("check prereq: %w", err)
		}
		if passing == nil {
			assessment, _ := u.assessmentRepo.GetByID(ctx, *track.PrereqAssessmentID)
			title := "required assessment"
			if assessment != nil {
				title = assessment.Title
			}
			return nil, fmt.Errorf("%w: must pass %q first", ErrPrereqNotMet, title)
		}
	}

	// ── Atomic: enrollment + status update ───────────────────────────────────
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	enrollment := &domain.Enrollment{CandidateID: candidateID, TrackID: trackID}
	enrollment, err = u.enrollmentRepo.Create(ctx, tx, enrollment)
	if err != nil {
		return nil, fmt.Errorf("create enrollment: %w", err)
	}

	if err := u.candidateRepo.UpdateStatus(ctx, tx, candidateID, domain.StatusInTraining, nil); err != nil {
		return nil, err
	}

	_ = u.eventUsecase.Log(ctx, tx, domain.EventEnrollmentCreated, candidateID, map[string]any{
		"track_id": trackID, "enrollment_id": enrollment.ID,
	})
	_ = u.eventUsecase.Log(ctx, tx, domain.EventStatusChanged, candidateID, map[string]any{
		"new_status": string(domain.StatusInTraining), "previous_status": string(candidate.Status),
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return enrollment, nil
}

func (u *enrollmentUsecase) GetTrack(ctx context.Context, trackID uuid.UUID) (*domain.LearningTrack, error) {
	track, err := u.trackRepo.GetByID(ctx, trackID)
	if err != nil {
		return nil, err
	}
	courses, err := u.trackRepo.GetCourses(ctx, trackID)
	if err != nil {
		return nil, err
	}
	track.Courses = courses
	return track, nil
}

func (u *enrollmentUsecase) GetCandidateEnrollments(ctx context.Context, candidateID uuid.UUID) ([]domain.Enrollment, error) {
	enrollments, err := u.enrollmentRepo.GetByCandidateID(ctx, candidateID)
	if err != nil {
		return nil, err
	}
	for i := range enrollments {
		total, _ := u.trackRepo.CountCourses(ctx, enrollments[i].TrackID)
		completed, _ := u.enrollmentRepo.CountCourseCompletionsPool(ctx, enrollments[i].ID)
		enrollments[i].Progress = &domain.Progress{Completed: completed, Total: total}
	}
	return enrollments, nil
}

// CompleteCourse is the critical atomic operation.
// ONE pgx.Tx owns ALL writes: CourseCompletion, Enrollment, Certificate, CandidateStatus.
func (u *enrollmentUsecase) CompleteCourse(ctx context.Context, enrollmentID, courseID uuid.UUID) (*domain.CourseCompletionResult, error) {
	// Pre-tx reads (safe to do outside tx)
	done, err := u.enrollmentRepo.IsCourseCompleted(ctx, enrollmentID, courseID)
	if err != nil {
		return nil, err
	}
	if done {
		return nil, ErrAlreadyCompleted
	}

	enrollment, err := u.enrollmentRepo.GetByID(ctx, enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("enrollment not found: %w", err)
	}

	course, err := u.trackRepo.GetCourseByID(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("course not found: %w", err)
	}
	if course.TrackID != enrollment.TrackID {
		return nil, ErrCourseNotInTrack
	}

	totalCourses, err := u.trackRepo.CountCourses(ctx, enrollment.TrackID)
	if err != nil {
		return nil, err
	}

	// ── BEGIN TRANSACTION ─────────────────────────────────────────────────────
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // no-op after Commit

	// Write 1: CourseCompletion
	completion, err := u.enrollmentRepo.CreateCourseCompletion(ctx, tx, &domain.CourseCompletion{
		EnrollmentID: enrollmentID,
		CourseID:     courseID,
	})
	if err != nil {
		return nil, fmt.Errorf("create course completion: %w", err)
	}

	// Count within same tx to get accurate post-insert count
	completedCount, err := u.enrollmentRepo.CountCourseCompletions(ctx, tx, enrollmentID)
	if err != nil {
		return nil, err
	}

	result := &domain.CourseCompletionResult{Completion: completion}

	if completedCount >= totalCourses {
		// ── Final course: full atomic issuance block ──────────────────────────
		// Write 2: Enrollment.completed_at
		if err := u.enrollmentRepo.SetCompletedAt(ctx, tx, enrollmentID); err != nil {
			return nil, fmt.Errorf("set enrollment completed_at: %w", err)
		}
		// Write 3+4: Certificate + CandidateStatus (inside same tx via certUsecase)
		cert, err := u.certUsecase.Issue(ctx, tx, enrollment.CandidateID, enrollment.TrackID)
		if err != nil {
			return nil, fmt.Errorf("certificate issuance failed, rolling back: %w", err)
		}
		// Write 5: events (inside same tx)
		_ = u.eventUsecase.Log(ctx, tx, domain.EventTrackCompleted, enrollment.CandidateID, map[string]any{
			"enrollment_id": enrollmentID, "track_id": enrollment.TrackID,
		})
		result.Certificate = cert
		result.TrackDone = true
	} else {
		_ = u.eventUsecase.Log(ctx, tx, domain.EventCourseCompleted, enrollment.CandidateID, map[string]any{
			"course_id": courseID, "progress": fmt.Sprintf("%d/%d", completedCount, totalCourses),
		})
	}

	// ── COMMIT — if anything above failed, defer Rollback fires instead ───────
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return result, nil
}
