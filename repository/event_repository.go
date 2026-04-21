package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"remconnect/domain"
)

type eventRepo struct {
	pool *pgxpool.Pool
}

func NewEventRepo(pool *pgxpool.Pool) domain.EventRepository {
	return &eventRepo{pool: pool}
}

func (r *eventRepo) Create(ctx context.Context, tx pgx.Tx, e *domain.Event) error {
	metaBytes, err := json.Marshal(e.Metadata)
	if err != nil {
		return fmt.Errorf("marshal event metadata: %w", err)
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO events (event_type, candidate_id, occurred_at, metadata)
		 VALUES ($1, $2, NOW(), $3)`,
		string(e.EventType), e.CandidateID, metaBytes)
	return err
}

func (r *eventRepo) GetByCandidateID(ctx context.Context, candidateID uuid.UUID) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, event_type, candidate_id, occurred_at, metadata
		 FROM events WHERE candidate_id=$1 ORDER BY occurred_at ASC`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("get events: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var e domain.Event
		var idStr, candStr, evtType string
		var metaBytes []byte
		if err := rows.Scan(&idStr, &evtType, &candStr, &e.OccurredAt, &metaBytes); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.ID, _ = uuid.Parse(idStr)
		e.CandidateID, _ = uuid.Parse(candStr)
		e.EventType = domain.EventType(evtType)
		if metaBytes != nil {
			_ = json.Unmarshal(metaBytes, &e.Metadata)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
