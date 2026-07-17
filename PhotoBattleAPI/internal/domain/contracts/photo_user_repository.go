package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
)

type PhotoUserRepository interface {
	Create(ctx context.Context, photo *domain.PhotoUser) error
	Update(ctx context.Context, photo *domain.PhotoUser) error
	GetByID(ctx context.Context, id uint) (*domain.PhotoUser, error)
	ListByUserID(ctx context.Context, userID uint) ([]domain.PhotoUser, error)
}
