package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

type enrollmentRepo struct {
	pool *pgxpool.Pool
}

func NewEnrollmentRepo(pool *pgxpool.Pool) domain.EnrollmentRepository {
	return &enrollmentRepo{pool: pool}
}

func (r *enrollmentRepo) Create(ctx context.Context, tx pgx.Tx, e *domain.Enrollment) (*domain.Enrollment, error) {
	var idStr string
	err := tx.QueryRow(ctx,
		`INSERT INTO enrollments (candidate_id, track_id, enrolled_at)
		 VALUES ($1, $2, NOW()) RETURNING id, enrolled_at`,
		e.CandidateID, e.TrackID).
		Scan(&idStr, &e.EnrolledAt)
	if err != nil {
		return nil, fmt.Errorf("create enrollment: %w", err)
	}
	e.ID, _ = uuid.Parse(idStr)
	return e, nil
}

func (r *enrollmentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Enrollment, error) {
	var e domain.Enrollment
	var idStr, candStr, trackStr string
	var completedAt *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT id, candidate_id, track_id, enrolled_at, completed_at FROM enrollments WHERE id=$1`, id).
		Scan(&idStr, &candStr, &trackStr, &e.EnrolledAt, &completedAt)
	if err != nil {
		return nil, fmt.Errorf("get enrollment: %w", err)
	}
	e.ID, _ = uuid.Parse(idStr)
	e.CandidateID, _ = uuid.Parse(candStr)
	e.TrackID, _ = uuid.Parse(trackStr)
	e.CompletedAt = completedAt
	return &e, nil
}

func (r *enrollmentRepo) GetByCandidateID(ctx context.Context, candidateID uuid.UUID) ([]domain.Enrollment, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, candidate_id, track_id, enrolled_at, completed_at
		 FROM enrollments WHERE candidate_id=$1 ORDER BY enrolled_at DESC`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("get enrollments: %w", err)
	}
	defer rows.Close()

	var enrollments []domain.Enrollment
	for rows.Next() {
		var e domain.Enrollment
		var idStr, candStr, trackStr string
		var completedAt *time.Time
		if err := rows.Scan(&idStr, &candStr, &trackStr, &e.EnrolledAt, &completedAt); err != nil {
			return nil, err
		}
		e.ID, _ = uuid.Parse(idStr)
		e.CandidateID, _ = uuid.Parse(candStr)
		e.TrackID, _ = uuid.Parse(trackStr)
		e.CompletedAt = completedAt
		enrollments = append(enrollments, e)
	}
	return enrollments, rows.Err()
}

func (r *enrollmentRepo) SetCompletedAt(ctx context.Context, tx pgx.Tx, enrollmentID uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE enrollments SET completed_at=NOW() WHERE id=$1`, enrollmentID)
	return err
}

func (r *enrollmentRepo) CreateCourseCompletion(ctx context.Context, tx pgx.Tx, c *domain.CourseCompletion) (*domain.CourseCompletion, error) {
	var idStr string
	err := tx.QueryRow(ctx,
		`INSERT INTO course_completions (enrollment_id, course_id, completed_at)
		 VALUES ($1, $2, NOW()) RETURNING id, completed_at`,
		c.EnrollmentID, c.CourseID).
		Scan(&idStr, &c.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("create course completion: %w", err)
	}
	c.ID, _ = uuid.Parse(idStr)
	return c, nil
}

func (r *enrollmentRepo) CountCourseCompletions(ctx context.Context, tx pgx.Tx, enrollmentID uuid.UUID) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM course_completions WHERE enrollment_id=$1`, enrollmentID).Scan(&count)
	return count, err
}

func (r *enrollmentRepo) CountCourseCompletionsPool(ctx context.Context, enrollmentID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM course_completions WHERE enrollment_id=$1`, enrollmentID).Scan(&count)
	return count, err
}

func (r *enrollmentRepo) IsCourseCompleted(ctx context.Context, enrollmentID, courseID uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM course_completions WHERE enrollment_id=$1 AND course_id=$2)`,
		enrollmentID, courseID).Scan(&exists)
	return exists, err
}
