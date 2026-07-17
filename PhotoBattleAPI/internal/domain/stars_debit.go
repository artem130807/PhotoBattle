package domain

import (
	"errors"
	"strings"
	"time"

	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

var (
	ErrStarsDebitUserRequired  = errors.New("stars debit user id is required")
	ErrStarsDebitAmountInvalid = errors.New("stars debit amount must be greater than zero")
	ErrStarsDebitReasonEmpty   = errors.New("stars debit reason is required")
)

type StarsDebit struct {
	ID             uint
	IdempotencyKey valueobjects.IdempotencyKey
	UserID         uint
	BattleID       *uint
	Amount         int64
	Reason         string
	CreatedAt      time.Time
}

func CreateStarsDebit(userID uint, battleID *uint, amount int64, reason string, key valueobjects.IdempotencyKey) (*StarsDebit, error) {
	debit := &StarsDebit{
		UserID:         userID,
		BattleID:       battleID,
		Amount:         amount,
		Reason:         strings.TrimSpace(reason),
		IdempotencyKey: key,
		CreatedAt:      time.Now().UTC(),
	}

	if err := debit.EnsureIdempotencyKey(); err != nil {
		return nil, err
	}
	if err := debit.Validate(); err != nil {
		return nil, err
	}

	return debit, nil
}

func (s *StarsDebit) EnsureIdempotencyKey() error {
	key, err := valueobjects.EnsureIdempotencyKey(s.IdempotencyKey)
	if err != nil {
		return err
	}

	s.IdempotencyKey = key
	return nil
}

func (s *StarsDebit) Validate() error {
	if s.UserID == 0 {
		return ErrStarsDebitUserRequired
	}
	if s.Amount <= 0 {
		return ErrStarsDebitAmountInvalid
	}
	if strings.TrimSpace(s.Reason) == "" {
		return ErrStarsDebitReasonEmpty
	}

	return nil
}
