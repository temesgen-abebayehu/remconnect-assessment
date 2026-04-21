package usecase

import (
	"context"

	"github.com/google/uuid"
	"remconnect/domain"
)

type candidateUsecase struct {
	candidateRepo  domain.CandidateRepository
	assessmentRepo domain.AssessmentRepository
	enrollmentRepo domain.EnrollmentRepository
	trackRepo      domain.TrackRepository
	eventRepo      domain.EventRepository
}

func NewCandidateUsecase(
	cr domain.CandidateRepository,
	ar domain.AssessmentRepository,
	er domain.EnrollmentRepository,
	tr domain.TrackRepository,
	evr domain.EventRepository,
) domain.CandidateUsecase {
	return &candidateUsecase{
		candidateRepo:  cr,
		assessmentRepo: ar,
		enrollmentRepo: er,
		trackRepo:      tr,
		eventRepo:      evr,
	}
}

func (u *candidateUsecase) GetAll(ctx context.Context) ([]domain.DashboardCandidate, error) {
	candidates, err := u.candidateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]domain.DashboardCandidate, 0, len(candidates))
	for i := range candidates {
		dc := domain.DashboardCandidate{Candidate: &candidates[i]}

		// Latest attempt
		attempts, _ := u.assessmentRepo.GetAttemptsByCandidate(ctx, candidates[i].ID)
		if len(attempts) > 0 {
			dc.LatestAttempt = &attempts[0] // already sorted DESC
		}

		// Enrollments with progress
		enrollments, _ := u.enrollmentRepo.GetByCandidateID(ctx, candidates[i].ID)
		for j := range enrollments {
			total, _ := u.trackRepo.CountCourses(ctx, enrollments[j].TrackID)
			completed, _ := u.enrollmentRepo.CountCourseCompletionsPool(ctx, enrollments[j].ID)
			enrollments[j].Progress = &domain.Progress{Completed: completed, Total: total}
		}
		dc.Enrollments = enrollments

		result = append(result, dc)
	}
	return result, nil
}

func (u *candidateUsecase) GetTimeline(ctx context.Context, candidateID uuid.UUID) ([]domain.Event, error) {
	return u.eventRepo.GetByCandidateID(ctx, candidateID)
}
