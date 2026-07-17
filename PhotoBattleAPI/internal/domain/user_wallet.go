package domain

import (
	"errors"
	"time"
)

var (
	ErrWalletUserRequired      = errors.New("wallet user id is required")
	ErrWalletAmountInvalid     = errors.New("wallet amount must be greater than zero")
	ErrWalletInsufficientFunds = errors.New("wallet has insufficient funds")
)

type UserWallet struct {
	ID        uint
	UserID    uint
	Balance   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func CreateWallet(userID uint) (*UserWallet, error) {
	if userID == 0 {
		return nil, ErrWalletUserRequired
	}

	now := time.Now().UTC()
	return &UserWallet{
		UserID:    userID,
		Balance:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (w *UserWallet) Credit(amount int64) error {
	if amount <= 0 {
		return ErrWalletAmountInvalid
	}

	w.Balance += amount
	w.UpdatedAt = time.Now().UTC()
	return nil
}

func (w *UserWallet) Debit(amount int64) error {
	if amount <= 0 {
		return ErrWalletAmountInvalid
	}
	if w.Balance < amount {
		return ErrWalletInsufficientFunds
	}

	w.Balance -= amount
	w.UpdatedAt = time.Now().UTC()
	return nil
}

func (w *UserWallet) CanDebit(amount int64) bool {
	return amount > 0 && w.Balance >= amount
}

func DebitedBalance(wallet *UserWallet, count int64) {
	_ = wallet.Debit(count)
}

func WritingBalance(wallet *UserWallet, count int64) {
	_ = wallet.Credit(count)
}
