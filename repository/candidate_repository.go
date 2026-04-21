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

type candidateRepo struct {
	pool *pgxpool.Pool
}

func NewCandidateRepo(pool *pgxpool.Pool) domain.CandidateRepository {
	return &candidateRepo{pool: pool}
}

func (r *candidateRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Candidate, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, name, status, cooldown_until FROM candidates WHERE id = $1`, id)
	return scanCandidate(row)
}

func (r *candidateRepo) GetAll(ctx context.Context) ([]domain.Candidate, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, status, cooldown_until FROM candidates ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("candidates getAll: %w", err)
	}
	defer rows.Close()

	var candidates []domain.Candidate
	for rows.Next() {
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, *c)
	}
	return candidates, rows.Err()
}

func (r *candidateRepo) UpdateStatus(ctx context.Context, tx pgx.Tx, id uuid.UUID, status domain.CandidateStatus, cooldownUntil interface{}) error {
	_, err := tx.Exec(ctx,
		`UPDATE candidates SET status = $1, cooldown_until = $2 WHERE id = $3`,
		string(status), cooldownUntil, id)
	if err != nil {
		return fmt.Errorf("update candidate status: %w", err)
	}
	return nil
}

func scanCandidate(row pgx.Row) (*domain.Candidate, error) {
	var c domain.Candidate
	var cooldown *time.Time
	var idStr, statusStr string

	if err := row.Scan(&idStr, &c.Name, &statusStr, &cooldown); err != nil {
		return nil, fmt.Errorf("scan candidate: %w", err)
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	c.ID = id
	c.Status = domain.CandidateStatus(statusStr)
	c.CooldownUntil = cooldown
	return &c, nil
}
