package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

type trackRepo struct {
	pool *pgxpool.Pool
}

func NewTrackRepo(pool *pgxpool.Pool) domain.TrackRepository {
	return &trackRepo{pool: pool}
}

func (r *trackRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.LearningTrack, error) {
	var t domain.LearningTrack
	var idStr string
	var prereqStr *string
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, prereq_assessment_id FROM learning_tracks WHERE id=$1`, id).
		Scan(&idStr, &t.Title, &t.Description, &prereqStr)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("track not found")
		}
		return nil, fmt.Errorf("get track: %w", err)
	}
	t.ID, _ = uuid.Parse(idStr)
	if prereqStr != nil {
		pid, _ := uuid.Parse(*prereqStr)
		t.PrereqAssessmentID = &pid
	}
	return &t, nil
}

func (r *trackRepo) GetCourses(ctx context.Context, trackID uuid.UUID) ([]domain.Course, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, track_id, title, sequence_order FROM courses WHERE track_id=$1 ORDER BY sequence_order`, trackID)
	if err != nil {
		return nil, fmt.Errorf("get courses: %w", err)
	}
	defer rows.Close()

	var courses []domain.Course
	for rows.Next() {
		var c domain.Course
		var idStr, trackStr string
		if err := rows.Scan(&idStr, &trackStr, &c.Title, &c.SequenceOrder); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}
		c.ID, _ = uuid.Parse(idStr)
		c.TrackID, _ = uuid.Parse(trackStr)
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (r *trackRepo) GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Course, error) {
	var c domain.Course
	var idStr, trackStr string
	err := r.pool.QueryRow(ctx,
		`SELECT id, track_id, title, sequence_order FROM courses WHERE id=$1`, courseID).
		Scan(&idStr, &trackStr, &c.Title, &c.SequenceOrder)
	if err != nil {
		return nil, fmt.Errorf("get course: %w", err)
	}
	c.ID, _ = uuid.Parse(idStr)
	c.TrackID, _ = uuid.Parse(trackStr)
	return &c, nil
}

func (r *trackRepo) CountCourses(ctx context.Context, trackID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM courses WHERE track_id=$1`, trackID).Scan(&count)
	return count, err
}
