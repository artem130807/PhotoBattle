package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrSessionUserRequired  = errors.New("session user id is required")
	ErrSessionStateRequired = errors.New("session state is required")
)

type UserSession struct {
	ID        uint
	UserID    uint
	State     string
	Data      string
	ExpiresAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func CreateUserSession(userID uint, state, data string, ttl time.Duration) (*UserSession, error) {
	if userID == 0 {
		return nil, ErrSessionUserRequired
	}

	normalizedState := strings.TrimSpace(state)
	if normalizedState == "" {
		return nil, ErrSessionStateRequired
	}

	now := time.Now().UTC()
	session := &UserSession{
		UserID:    userID,
		State:     normalizedState,
		Data:      data,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if ttl > 0 {
		expiresAt := now.Add(ttl)
		session.ExpiresAt = &expiresAt
	}

	return session, nil
}

func (s *UserSession) SetState(state string) error {
	normalizedState := strings.TrimSpace(state)
	if normalizedState == "" {
		return ErrSessionStateRequired
	}

	s.State = normalizedState
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *UserSession) SetData(data string) {
	s.Data = data
	s.UpdatedAt = time.Now().UTC()
}

func (s *UserSession) Extend(ttl time.Duration) {
	if ttl <= 0 {
		return
	}

	expiresAt := time.Now().UTC().Add(ttl)
	s.ExpiresAt = &expiresAt
	s.UpdatedAt = time.Now().UTC()
}

func (s *UserSession) IsExpired(at time.Time) bool {
	if s.ExpiresAt == nil {
		return false
	}

	return at.After(*s.ExpiresAt)
}
