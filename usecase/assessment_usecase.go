package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

var (
	ErrCooldownActive   = errors.New("cooldown active")
	ErrAttemptExpired   = errors.New("assessment time limit exceeded")
	ErrAttemptNotFound  = errors.New("attempt not found")
	ErrAlreadySubmitted = errors.New("attempt already submitted")
)

type assessmentUsecase struct {
	assessmentRepo domain.AssessmentRepository
	candidateRepo  domain.CandidateRepository
	eventUsecase   domain.EventUsecase
	pool           *pgxpool.Pool
}

func NewAssessmentUsecase(
	ar domain.AssessmentRepository,
	cr domain.CandidateRepository,
	eu domain.EventUsecase,
	pool *pgxpool.Pool,
) domain.AssessmentUsecase {
	return &assessmentUsecase{assessmentRepo: ar, candidateRepo: cr, eventUsecase: eu, pool: pool}
}

func (u *assessmentUsecase) StartAssessment(ctx context.Context, assessmentID, candidateID uuid.UUID) (*domain.StartAssessmentResult, error) {
	candidate, err := u.candidateRepo.GetByID(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("candidate not found: %w", err)
	}

	if err := u.checkCooldown(candidate); err != nil {
		return nil, err
	}

	assessment, err := u.assessmentRepo.GetByID(ctx, assessmentID)
	if err != nil {
		return nil, fmt.Errorf("assessment not found: %w", err)
	}

	now := time.Now()
	attempt := &domain.AssessmentAttempt{
		CandidateID:  candidateID,
		AssessmentID: assessmentID,
		StartedAt:    now,
		ExpiresAt:    now.Add(time.Duration(assessment.TimeLimitSeconds) * time.Second),
	}

	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	attempt, err = u.assessmentRepo.CreateAttempt(ctx, attempt)
	if err != nil {
		return nil, err
	}

	// Update status to assessment_pending if not already
	if candidate.Status == domain.StatusApplied {
		_ = u.candidateRepo.UpdateStatus(ctx, tx, candidateID, domain.StatusAssessmentPending, nil)
	}

	_ = u.eventUsecase.Log(ctx, tx, domain.EventAssessmentStarted, candidateID, map[string]any{
		"assessment_id": assessmentID,
		"attempt_id":    attempt.ID,
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	questions, err := u.assessmentRepo.GetQuestions(ctx, assessmentID)
	if err != nil {
		return nil, err
	}
	// Strip correct answers before sending
	for i := range questions {
		questions[i].CorrectAnswer = ""
	}

	return &domain.StartAssessmentResult{
		AttemptID: attempt.ID,
		ExpiresAt: attempt.ExpiresAt.Format(time.RFC3339),
		Questions: questions,
	}, nil
}

func (u *assessmentUsecase) SubmitAssessment(
	ctx context.Context,
	assessmentID, candidateID, attemptID uuid.UUID,
	answers map[string]string,
) (*domain.SubmitAssessmentResult, error) {
	candidate, err := u.candidateRepo.GetByID(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("candidate not found: %w", err)
	}
	if err := u.checkCooldown(candidate); err != nil {
		return nil, err
	}

	attempt, err := u.assessmentRepo.GetAttemptByID(ctx, attemptID)
	if err != nil {
		return nil, ErrAttemptNotFound
	}
	if attempt.CandidateID != candidateID || attempt.AssessmentID != assessmentID {
		return nil, errors.New("attempt does not belong to this candidate/assessment")
	}
	if attempt.SubmittedAt != nil {
		return nil, ErrAlreadySubmitted
	}

	now := time.Now()
	if now.After(attempt.ExpiresAt) {
		return nil, ErrAttemptExpired
	}

	questions, err := u.assessmentRepo.GetQuestions(ctx, assessmentID)
	if err != nil {
		return nil, err
	}
	assessment, err := u.assessmentRepo.GetByID(ctx, assessmentID)
	if err != nil {
		return nil, err
	}

	// Score
	correct := 0
	for _, q := range questions {
		if answers[q.ID.String()] == q.CorrectAnswer {
			correct++
		}
	}
	score := float64(correct) / float64(len(questions))
	passed := score >= assessment.PassingThreshold

	attempt.SubmittedAt = &now
	attempt.Score = &score
	attempt.Passed = &passed

	if err := u.assessmentRepo.UpdateAttempt(ctx, attempt); err != nil {
		return nil, err
	}

	// Determine new status and cooldown
	newStatus := candidate.Status
	var cooldownUntil interface{}
	if !passed {
		newStatus = domain.StatusAssessmentFailedCooldown
		t := now.Add(1 * time.Minute)
		cooldownUntil = t
	}

	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if !passed {
		if err := u.candidateRepo.UpdateStatus(ctx, tx, candidateID, newStatus, cooldownUntil); err != nil {
			return nil, err
		}
		_ = u.eventUsecase.Log(ctx, tx, domain.EventCooldownStarted, candidateID, map[string]any{
			"cooldown_until": cooldownUntil,
		})
	}

	_ = u.eventUsecase.Log(ctx, tx, domain.EventAssessmentSubmitted, candidateID, map[string]any{
		"attempt_id": attemptID,
		"score":      score,
		"passed":     passed,
	})

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	msg := "Passed! You are now eligible for enrollment."
	if !passed {
		msg = fmt.Sprintf("Score: %.0f%%. Required: %.0f%%. Cooldown of 1 minute applied.", score*100, assessment.PassingThreshold*100)
	}

	return &domain.SubmitAssessmentResult{Score: score, Passed: passed, Message: msg}, nil
}

func (u *assessmentUsecase) GetAssessmentStatus(ctx context.Context, candidateID uuid.UUID) (*domain.AssessmentStatusResult, error) {
	candidate, err := u.candidateRepo.GetByID(ctx, candidateID)
	if err != nil {
		return nil, err
	}
	attempts, err := u.assessmentRepo.GetAttemptsByCandidate(ctx, candidateID)
	if err != nil {
		return nil, err
	}
	return &domain.AssessmentStatusResult{Candidate: candidate, Attempts: attempts}, nil
}

// checkCooldown returns a descriptive error if the candidate is in active cooldown.
func (u *assessmentUsecase) checkCooldown(c *domain.Candidate) error {
	if c.Status == domain.StatusAssessmentFailedCooldown && c.CooldownUntil != nil {
		remaining := time.Until(*c.CooldownUntil)
		if remaining > 0 {
			return fmt.Errorf("%w: retry in %d seconds", ErrCooldownActive, int(remaining.Seconds()))
		}
	}
	return nil
}
