package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

type certificateRepo struct {
	pool *pgxpool.Pool
}

func NewCertificateRepo(pool *pgxpool.Pool) domain.CertificateRepository {
	return &certificateRepo{pool: pool}
}

func (r *certificateRepo) Create(ctx context.Context, tx pgx.Tx, cert *domain.Certificate) (*domain.Certificate, error) {
	var idStr string
	err := tx.QueryRow(ctx,
		`INSERT INTO certificates (candidate_id, track_id, issued_at)
		 VALUES ($1, $2, NOW()) RETURNING id, issued_at`,
		cert.CandidateID, cert.TrackID).
		Scan(&idStr, &cert.IssuedAt)
	if err != nil {
		return nil, fmt.Errorf("create certificate: %w", err)
	}
	cert.ID, _ = uuid.Parse(idStr)
	return cert, nil
}

func (r *certificateRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Certificate, error) {
	var cert domain.Certificate
	var idStr, candStr, trackStr string
	err := r.pool.QueryRow(ctx,
		`SELECT id, candidate_id, track_id, issued_at FROM certificates WHERE id=$1`, id).
		Scan(&idStr, &candStr, &trackStr, &cert.IssuedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get certificate: %w", err)
	}
	cert.ID, _ = uuid.Parse(idStr)
	cert.CandidateID, _ = uuid.Parse(candStr)
	cert.TrackID, _ = uuid.Parse(trackStr)
	return &cert, nil
}
