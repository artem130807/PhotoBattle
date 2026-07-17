package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

type StarsDebitRepository interface {
	Create(ctx context.Context, debit *domain.StarsDebit) error
	GetByIdempotencyKey(ctx context.Context, key valueobjects.IdempotencyKey) (*domain.StarsDebit, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.StarsDebit, error)
}
