package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
)

type BattleRepository interface {
	Create(ctx context.Context, battle *domain.Battle) error
	Update(ctx context.Context, battle *domain.Battle) error
	GetByID(ctx context.Context, id uint) (*domain.Battle, error)
	ListActive(ctx context.Context) ([]domain.Battle, error)
}
