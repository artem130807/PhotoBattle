package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrUserNameRequired = errors.New("user name is required")
	ErrUserNameTooLong  = errors.New("user name is too long")
)

type User struct {
	ID                 uint
	TelegramID         *int64
	Name               string
	IssubscribeChannel bool
	CreatedAt          time.Time
}

func CreateUser(telegramID *int64, name string) (*User, error) {
	normalizedName := strings.TrimSpace(name)
	if normalizedName == "" {
		return nil, ErrUserNameRequired
	}
	if len(normalizedName) > 128 {
		return nil, ErrUserNameTooLong
	}

	now := time.Now().UTC()
	user := &User{
		TelegramID:         telegramID,
		Name:               normalizedName,
		IssubscribeChannel: false,
		CreatedAt:          now,
	}

	return user, nil
}

func (u *User) Rename(name string) error {
	normalizedName := strings.TrimSpace(name)
	if normalizedName == "" {
		return ErrUserNameRequired
	}
	if len(normalizedName) > 128 {
		return ErrUserNameTooLong
	}

	u.Name = normalizedName
	return nil
}

func (u *User) SubscribeChannel() {
	u.IssubscribeChannel = true
}

func (u *User) UnsubscribeChannel() {
	u.IssubscribeChannel = false
}

func SubscribeChannel(user *User) {
	user.SubscribeChannel()
}
