package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
)

type UserWalletRepository interface {
	Create(ctx context.Context, wallet *domain.UserWallet) error
	Update(ctx context.Context, wallet *domain.UserWallet) error
	GetByID(ctx context.Context, id uint) (*domain.UserWallet, error)
	GetByUserID(ctx context.Context, userID uint) (*domain.UserWallet, error)
}
