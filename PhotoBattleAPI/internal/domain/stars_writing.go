package domain

import (
	"errors"
	"strings"
	"time"

	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

var (
	ErrStarsWritingUserRequired  = errors.New("stars writing user id is required")
	ErrStarsWritingAmountInvalid = errors.New("stars writing amount must be greater than zero")
	ErrStarsWritingReasonEmpty   = errors.New("stars writing reason is required")
)

type StarsWriting struct {
	ID             uint
	IdempotencyKey valueobjects.IdempotencyKey
	UserID         uint
	BattleID       *uint
	Amount         int64
	Reason         string
	CreatedAt      time.Time
}

func CreateStarsWriting(userID uint, battleID *uint, amount int64, reason string, key valueobjects.IdempotencyKey) (*StarsWriting, error) {
	writing := &StarsWriting{
		UserID:         userID,
		BattleID:       battleID,
		Amount:         amount,
		Reason:         strings.TrimSpace(reason),
		IdempotencyKey: key,
		CreatedAt:      time.Now().UTC(),
	}

	if err := writing.EnsureIdempotencyKey(); err != nil {
		return nil, err
	}
	if err := writing.Validate(); err != nil {
		return nil, err
	}

	return writing, nil
}

func (s *StarsWriting) EnsureIdempotencyKey() error {
	key, err := valueobjects.EnsureIdempotencyKey(s.IdempotencyKey)
	if err != nil {
		return err
	}

	s.IdempotencyKey = key
	return nil
}

func (s *StarsWriting) Validate() error {
	if s.UserID == 0 {
		return ErrStarsWritingUserRequired
	}
	if s.Amount <= 0 {
		return ErrStarsWritingAmountInvalid
	}
	if strings.TrimSpace(s.Reason) == "" {
		return ErrStarsWritingReasonEmpty
	}

	return nil
}
