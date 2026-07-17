package domain

import (
	"errors"
	"time"

	valueobjects "PhotoBattleAPI/internal/domain/value_objects"
)

var (
	ErrWalletTransactionUserRequired   = errors.New("wallet transaction user id is required")
	ErrWalletTransactionWalletRequired = errors.New("wallet transaction wallet id is required")
	ErrInvalidWalletTransactionAmount = errors.New("wallet transaction amount must be greater than zero")
	ErrInvalidWalletTransactionType   = errors.New("invalid wallet transaction type")
	ErrInvalidWalletTransactionStatus = errors.New("invalid wallet transaction status")
	ErrInvalidWalletTransactionSource = errors.New("invalid wallet transaction source")
	ErrWalletTransactionTerminalState = errors.New("wallet transaction already in terminal state")
)

type WalletTransactionType string

const (
	WalletTransactionTypeTopUp  WalletTransactionType = "topup"
	WalletTransactionTypeDebit  WalletTransactionType = "debit"
	WalletTransactionTypeCredit WalletTransactionType = "credit"
	WalletTransactionTypeRefund WalletTransactionType = "refund"
)

type WalletTransactionStatus string

const (
	WalletTransactionStatusPending   WalletTransactionStatus = "pending"
	WalletTransactionStatusCompleted WalletTransactionStatus = "completed"
	WalletTransactionStatusFailed    WalletTransactionStatus = "failed"
	WalletTransactionStatusCanceled  WalletTransactionStatus = "canceled"
)

type WalletTransactionSource string

const (
	WalletTransactionSourceTelegramStars WalletTransactionSource = "telegram_stars"
	WalletTransactionSourceBattleEntry   WalletTransactionSource = "battle_entry"
	WalletTransactionSourceBattleReward  WalletTransactionSource = "battle_reward"
	WalletTransactionSourceAdmin         WalletTransactionSource = "admin"
)

type WalletTransaction struct {
	ID             uint
	UserID         uint
	WalletID       uint
	Type           WalletTransactionType
	Status         WalletTransactionStatus
	Source         WalletTransactionSource
	Amount         int64
	BattleID       *uint
	IdempotencyKey valueobjects.IdempotencyKey
	Description    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewWalletTransaction(
	userID uint,
	walletID uint,
	transactionType WalletTransactionType,
	source WalletTransactionSource,
	amount int64,
	battleID *uint,
	description string,
	idempotencyKey valueobjects.IdempotencyKey,
) (*WalletTransaction, error) {
	now := time.Now().UTC()
	transaction := &WalletTransaction{
		UserID:         userID,
		WalletID:       walletID,
		Type:           transactionType,
		Status:         WalletTransactionStatusPending,
		Source:         source,
		Amount:         amount,
		BattleID:       battleID,
		IdempotencyKey: idempotencyKey,
		Description:    description,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := transaction.EnsureIdempotencyKey(); err != nil {
		return nil, err
	}
	if err := transaction.Validate(); err != nil {
		return nil, err
	}

	return transaction, nil
}

func (t *WalletTransaction) EnsureIdempotencyKey() error {
	key, err := valueobjects.EnsureIdempotencyKey(t.IdempotencyKey)
	if err != nil {
		return err
	}

	t.IdempotencyKey = key
	return nil
}

func (t *WalletTransaction) Validate() error {
	if t.UserID == 0 {
		return ErrWalletTransactionUserRequired
	}
	if t.WalletID == 0 {
		return ErrWalletTransactionWalletRequired
	}
	if t.Amount <= 0 {
		return ErrInvalidWalletTransactionAmount
	}

	if !isValidWalletTransactionType(t.Type) {
		return ErrInvalidWalletTransactionType
	}

	if !isValidWalletTransactionStatus(t.Status) {
		return ErrInvalidWalletTransactionStatus
	}

	if !isValidWalletTransactionSource(t.Source) {
		return ErrInvalidWalletTransactionSource
	}

	return nil
}

func (t *WalletTransaction) MarkCompleted() error {
	if t.IsTerminal() {
		return ErrWalletTransactionTerminalState
	}

	t.Status = WalletTransactionStatusCompleted
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (t *WalletTransaction) MarkFailed() error {
	if t.IsTerminal() {
		return ErrWalletTransactionTerminalState
	}

	t.Status = WalletTransactionStatusFailed
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (t *WalletTransaction) MarkCanceled() error {
	if t.IsTerminal() {
		return ErrWalletTransactionTerminalState
	}

	t.Status = WalletTransactionStatusCanceled
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (t *WalletTransaction) IsTerminal() bool {
	return t.Status == WalletTransactionStatusCompleted ||
		t.Status == WalletTransactionStatusFailed ||
		t.Status == WalletTransactionStatusCanceled
}

func isValidWalletTransactionType(value WalletTransactionType) bool {
	switch value {
	case WalletTransactionTypeTopUp, WalletTransactionTypeDebit, WalletTransactionTypeCredit, WalletTransactionTypeRefund:
		return true
	default:
		return false
	}
}

func isValidWalletTransactionStatus(value WalletTransactionStatus) bool {
	switch value {
	case WalletTransactionStatusPending, WalletTransactionStatusCompleted, WalletTransactionStatusFailed, WalletTransactionStatusCanceled:
		return true
	default:
		return false
	}
}

func isValidWalletTransactionSource(value WalletTransactionSource) bool {
	switch value {
	case WalletTransactionSourceTelegramStars, WalletTransactionSourceBattleEntry, WalletTransactionSourceBattleReward, WalletTransactionSourceAdmin:
		return true
	default:
		return false
	}
}
