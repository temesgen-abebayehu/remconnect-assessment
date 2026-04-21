package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"remconnect/domain"
)

type eventUsecase struct {
	eventRepo domain.EventRepository
}

func NewEventUsecase(repo domain.EventRepository) domain.EventUsecase {
	return &eventUsecase{eventRepo: repo}
}

func (u *eventUsecase) Log(ctx context.Context, tx pgx.Tx, eventType domain.EventType, candidateID uuid.UUID, metadata map[string]any) error {
	return u.eventRepo.Create(ctx, tx, &domain.Event{
		EventType:   eventType,
		CandidateID: candidateID,
		Metadata:    metadata,
	})
}

func (u *eventUsecase) GetTimeline(ctx context.Context, candidateID uuid.UUID) ([]domain.Event, error) {
	return u.eventRepo.GetByCandidateID(ctx, candidateID)
}
