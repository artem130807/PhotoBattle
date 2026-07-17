package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
)

type EventStoreRepository interface {
	Append(ctx context.Context, event *domain.EventStore) error
	ListByAggregate(ctx context.Context, aggregateType, aggregateID string) ([]domain.EventStore, error)
}
