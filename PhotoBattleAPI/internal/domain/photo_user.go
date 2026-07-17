package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrPhotoUserIDRequired        = errors.New("photo user id is required")
	ErrPhotoTelegramIDRequired    = errors.New("photo telegram id is required")
	ErrPhotoCaptionTooLong        = errors.New("photo caption is too long")
	ErrPhotoAlreadyArchived       = errors.New("photo is already archived")
	ErrPhotoAlreadyActivated      = errors.New("photo is already active")
	maxPhotoCaptionLength         = 512
)

type PhotoUser struct {
	ID         uint
	UserID     uint
	TelegramID string
	Caption    string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func CreatePhotoUser(userID uint, telegramID, caption string) (*PhotoUser, error) {
	now := time.Now().UTC()
	photo := &PhotoUser{
		UserID:     userID,
		TelegramID: strings.TrimSpace(telegramID),
		Caption:    strings.TrimSpace(caption),
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := photo.Validate(); err != nil {
		return nil, err
	}

	return photo, nil
}

func (p *PhotoUser) Validate() error {
	if p.UserID == 0 {
		return ErrPhotoUserIDRequired
	}
	if strings.TrimSpace(p.TelegramID) == "" {
		return ErrPhotoTelegramIDRequired
	}
	if len(p.Caption) > maxPhotoCaptionLength {
		return ErrPhotoCaptionTooLong
	}

	return nil
}

func (p *PhotoUser) UpdateCaption(caption string) error {
	normalizedCaption := strings.TrimSpace(caption)
	if len(normalizedCaption) > maxPhotoCaptionLength {
		return ErrPhotoCaptionTooLong
	}

	p.Caption = normalizedCaption
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p *PhotoUser) Archive() error {
	if !p.IsActive {
		return ErrPhotoAlreadyArchived
	}

	p.IsActive = false
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p *PhotoUser) Activate() error {
	if p.IsActive {
		return ErrPhotoAlreadyActivated
	}

	p.IsActive = true
	p.UpdatedAt = time.Now().UTC()
	return nil
}
