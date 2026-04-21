package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"remconnect/domain"
)

type certificateUsecase struct {
	certRepo      domain.CertificateRepository
	candidateRepo domain.CandidateRepository
	trackRepo     domain.TrackRepository
	eventUsecase  domain.EventUsecase
}

func NewCertificateUsecase(
	cr domain.CertificateRepository,
	canRepo domain.CandidateRepository,
	tr domain.TrackRepository,
	eu domain.EventUsecase,
) domain.CertificateUsecase {
	return &certificateUsecase{
		certRepo:      cr,
		candidateRepo: canRepo,
		trackRepo:     tr,
		eventUsecase:  eu,
	}
}

// Issue runs entirely inside the caller's pgx.Tx.
// It does NOT open its own transaction — atomicity is the caller's responsibility.
func (u *certificateUsecase) Issue(ctx context.Context, tx pgx.Tx, candidateID, trackID uuid.UUID) (*domain.Certificate, error) {
	cert := &domain.Certificate{
		CandidateID: candidateID,
		TrackID:     trackID,
	}
	cert, err := u.certRepo.Create(ctx, tx, cert)
	if err != nil {
		return nil, fmt.Errorf("issue certificate: %w", err)
	}

	if err := u.candidateRepo.UpdateStatus(ctx, tx, candidateID, domain.StatusCertified, nil); err != nil {
		return nil, fmt.Errorf("update candidate to certified: %w", err)
	}

	_ = u.eventUsecase.Log(ctx, tx, domain.EventCertificateIssued, candidateID, map[string]any{
		"certificate_id": cert.ID,
		"track_id":       trackID,
	})
	_ = u.eventUsecase.Log(ctx, tx, domain.EventStatusChanged, candidateID, map[string]any{
		"new_status": string(domain.StatusCertified),
	})

	return cert, nil
}

func (u *certificateUsecase) Verify(ctx context.Context, certID uuid.UUID) (*domain.VerifyResult, error) {
	cert, err := u.certRepo.GetByID(ctx, certID)
	if err != nil || cert == nil {
		return &domain.VerifyResult{Valid: false}, nil
	}

	candidate, err := u.candidateRepo.GetByID(ctx, cert.CandidateID)
	if err != nil {
		return nil, fmt.Errorf("verify: get candidate: %w", err)
	}

	track, err := u.trackRepo.GetByID(ctx, cert.TrackID)
	if err != nil {
		return nil, fmt.Errorf("verify: get track: %w", err)
	}

	return &domain.VerifyResult{
		Valid:         true,
		Certificate:   cert,
		CandidateName: candidate.Name,
		TrackTitle:    track.Title,
		Issuer:        "RemConnect",
	}, nil
}
