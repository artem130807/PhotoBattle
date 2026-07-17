package domain

import (
	"errors"
	"time"
)

type BattleStatus string

const (
	BattleStatusPending  BattleStatus = "pending"
	BattleStatusActive   BattleStatus = "active"
	BattleStatusFinished BattleStatus = "finished"
	BattleStatusCanceled BattleStatus = "canceled"
)

var (
	ErrBattlePhotoRequired      = errors.New("battle photos are required")
	ErrBattleSamePhoto          = errors.New("battle photos must be different")
	ErrBattleStarsRequired      = errors.New("battle stars count must be greater than zero")
	ErrBattleStatusInvalid      = errors.New("battle status is invalid")
	ErrBattleCannotStart        = errors.New("battle can only be started from pending status")
	ErrBattleCannotFinish       = errors.New("battle can only be finished from active status")
	ErrBattleCannotCancel       = errors.New("battle cannot be canceled from current status")
	ErrBattleWinnerPhotoInvalid = errors.New("winner photo does not belong to battle")
)

type Battle struct {
	ID            uint
	FirstPhotoID  uint
	SecondPhotoID uint
	WinnerPhotoID *uint
	Status        BattleStatus
	StarsCount    int64
	CreatedAt     time.Time
	StartedAt     *time.Time
	FinishedAt    *time.Time
}

func CreateBattle(firstPhotoID, secondPhotoID uint, starsCount int64) (*Battle, error) {
	battle := &Battle{
		FirstPhotoID:  firstPhotoID,
		SecondPhotoID: secondPhotoID,
		Status:        BattleStatusPending,
		StarsCount:    starsCount,
		CreatedAt:     time.Now().UTC(),
	}

	if err := battle.Validate(); err != nil {
		return nil, err
	}

	return battle, nil
}

func (b *Battle) Validate() error {
	if b.FirstPhotoID == 0 || b.SecondPhotoID == 0 {
		return ErrBattlePhotoRequired
	}
	if b.FirstPhotoID == b.SecondPhotoID {
		return ErrBattleSamePhoto
	}
	if b.StarsCount <= 0 {
		return ErrBattleStarsRequired
	}
	if !isValidBattleStatus(b.Status) {
		return ErrBattleStatusInvalid
	}

	return nil
}

func (b *Battle) Start() error {
	if b.Status != BattleStatusPending {
		return ErrBattleCannotStart
	}

	now := time.Now().UTC()
	b.Status = BattleStatusActive
	b.StartedAt = &now
	return nil
}

func (b *Battle) Finish(winnerPhotoID uint) error {
	if b.Status != BattleStatusActive {
		return ErrBattleCannotFinish
	}
	if !b.ContainsPhoto(winnerPhotoID) {
		return ErrBattleWinnerPhotoInvalid
	}

	now := time.Now().UTC()
	b.WinnerPhotoID = &winnerPhotoID
	b.Status = BattleStatusFinished
	b.FinishedAt = &now
	return nil
}

func (b *Battle) Cancel() error {
	if b.Status == BattleStatusFinished || b.Status == BattleStatusCanceled {
		return ErrBattleCannotCancel
	}

	now := time.Now().UTC()
	b.Status = BattleStatusCanceled
	b.FinishedAt = &now
	return nil
}

func (b *Battle) ContainsPhoto(photoID uint) bool {
	return photoID != 0 && (photoID == b.FirstPhotoID || photoID == b.SecondPhotoID)
}

func isValidBattleStatus(status BattleStatus) bool {
	switch status {
	case BattleStatusPending, BattleStatusActive, BattleStatusFinished, BattleStatusCanceled:
		return true
	default:
		return false
	}
}
