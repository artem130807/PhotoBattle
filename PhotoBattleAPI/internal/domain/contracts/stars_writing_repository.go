package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

type StarsWritingRepository interface {
	Create(ctx context.Context, writing *domain.StarsWriting) error
	GetByIdempotencyKey(ctx context.Context, key valueobjects.IdempotencyKey) (*domain.StarsWriting, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.StarsWriting, error)
}
