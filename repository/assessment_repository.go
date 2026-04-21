package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

type assessmentRepo struct {
	pool *pgxpool.Pool
}

func NewAssessmentRepo(pool *pgxpool.Pool) domain.AssessmentRepository {
	return &assessmentRepo{pool: pool}
}

func (r *assessmentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Assessment, error) {
	var a domain.Assessment
	var idStr string
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, passing_threshold, time_limit_seconds FROM assessments WHERE id = $1`, id).
		Scan(&idStr, &a.Title, &a.PassingThreshold, &a.TimeLimitSeconds)
	if err != nil {
		return nil, fmt.Errorf("assessment getByID: %w", err)
	}
	a.ID, _ = uuid.Parse(idStr)
	return &a, nil
}

func (r *assessmentRepo) GetQuestions(ctx context.Context, assessmentID uuid.UUID) ([]domain.Question, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, assessment_id, prompt, choices, correct_answer, sequence_order
		 FROM questions WHERE assessment_id = $1 ORDER BY sequence_order`, assessmentID)
	if err != nil {
		return nil, fmt.Errorf("get questions: %w", err)
	}
	defer rows.Close()

	var questions []domain.Question
	for rows.Next() {
		var q domain.Question
		var idStr, assessIDStr string
		var choicesJSON []byte
		if err := rows.Scan(&idStr, &assessIDStr, &q.Prompt, &choicesJSON, &q.CorrectAnswer, &q.SequenceOrder); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		q.ID, _ = uuid.Parse(idStr)
		q.AssessmentID, _ = uuid.Parse(assessIDStr)
		if err := json.Unmarshal(choicesJSON, &q.Choices); err != nil {
			return nil, fmt.Errorf("unmarshal choices: %w", err)
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func (r *assessmentRepo) CreateAttempt(ctx context.Context, attempt *domain.AssessmentAttempt) (*domain.AssessmentAttempt, error) {
	var idStr string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO assessment_attempts (candidate_id, assessment_id, started_at, expires_at)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		attempt.CandidateID, attempt.AssessmentID, attempt.StartedAt, attempt.ExpiresAt).
		Scan(&idStr)
	if err != nil {
		return nil, fmt.Errorf("create attempt: %w", err)
	}
	attempt.ID, _ = uuid.Parse(idStr)
	return attempt, nil
}

func (r *assessmentRepo) GetAttemptByID(ctx context.Context, attemptID uuid.UUID) (*domain.AssessmentAttempt, error) {
	var a domain.AssessmentAttempt
	var idStr, candStr, assessStr string
	var submittedAt *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT id, candidate_id, assessment_id, started_at, expires_at, submitted_at, score, passed
		 FROM assessment_attempts WHERE id = $1`, attemptID).
		Scan(&idStr, &candStr, &assessStr, &a.StartedAt, &a.ExpiresAt, &submittedAt, &a.Score, &a.Passed)
	if err != nil {
		return nil, fmt.Errorf("get attempt: %w", err)
	}
	a.ID, _ = uuid.Parse(idStr)
	a.CandidateID, _ = uuid.Parse(candStr)
	a.AssessmentID, _ = uuid.Parse(assessStr)
	a.SubmittedAt = submittedAt
	return &a, nil
}

func (r *assessmentRepo) UpdateAttempt(ctx context.Context, attempt *domain.AssessmentAttempt) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE assessment_attempts SET submitted_at=$1, score=$2, passed=$3 WHERE id=$4`,
		attempt.SubmittedAt, attempt.Score, attempt.Passed, attempt.ID)
	return err
}

func (r *assessmentRepo) GetPassingAttempt(ctx context.Context, candidateID, assessmentID uuid.UUID) (*domain.AssessmentAttempt, error) {
	var a domain.AssessmentAttempt
	var idStr, candStr, assessStr string
	err := r.pool.QueryRow(ctx,
		`SELECT id, candidate_id, assessment_id, started_at, expires_at, submitted_at, score, passed
		 FROM assessment_attempts
		 WHERE candidate_id=$1 AND assessment_id=$2 AND passed=true LIMIT 1`,
		candidateID, assessmentID).
		Scan(&idStr, &candStr, &assessStr, &a.StartedAt, &a.ExpiresAt, &a.SubmittedAt, &a.Score, &a.Passed)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get passing attempt: %w", err)
	}
	a.ID, _ = uuid.Parse(idStr)
	a.CandidateID, _ = uuid.Parse(candStr)
	a.AssessmentID, _ = uuid.Parse(assessStr)
	return &a, nil
}

func (r *assessmentRepo) GetAttemptsByCandidate(ctx context.Context, candidateID uuid.UUID) ([]domain.AssessmentAttempt, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, candidate_id, assessment_id, started_at, expires_at, submitted_at, score, passed
		 FROM assessment_attempts WHERE candidate_id=$1 ORDER BY started_at DESC`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("get attempts by candidate: %w", err)
	}
	defer rows.Close()

	var attempts []domain.AssessmentAttempt
	for rows.Next() {
		var a domain.AssessmentAttempt
		var idStr, candStr, assessStr string
		var submittedAt *time.Time
		if err := rows.Scan(&idStr, &candStr, &assessStr, &a.StartedAt, &a.ExpiresAt, &submittedAt, &a.Score, &a.Passed); err != nil {
			return nil, fmt.Errorf("scan attempt: %w", err)
		}
		a.ID, _ = uuid.Parse(idStr)
		a.CandidateID, _ = uuid.Parse(candStr)
		a.AssessmentID, _ = uuid.Parse(assessStr)
		a.SubmittedAt = submittedAt
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}
