package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

type WalletTransactionRepository interface {
	Create(ctx context.Context, transaction *domain.WalletTransaction) error
	Update(ctx context.Context, transaction *domain.WalletTransaction) error
	GetByID(ctx context.Context, id uint) (*domain.WalletTransaction, error)
	GetByIdempotencyKey(ctx context.Context, key valueobjects.IdempotencyKey) (*domain.WalletTransaction, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.WalletTransaction, error)
}
