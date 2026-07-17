package contracts

import (
	"context"

	"PhotoBattleAPI/internal/domain"
)

type UserSessionRepository interface {
	Create(ctx context.Context, session *domain.UserSession) error
	Update(ctx context.Context, session *domain.UserSession) error
	GetByID(ctx context.Context, id uint) (*domain.UserSession, error)
	GetActiveByUserID(ctx context.Context, userID uint) (*domain.UserSession, error)
}
