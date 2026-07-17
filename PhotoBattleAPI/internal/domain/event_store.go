package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEventAggregateTypeRequired = errors.New("event aggregate type is required")
	ErrEventAggregateIDRequired   = errors.New("event aggregate id is required")
	ErrEventTypeRequired          = errors.New("event type is required")
	ErrEventPayloadRequired       = errors.New("event payload is required")
	ErrEventVersionInvalid        = errors.New("event version must be greater than zero")
)

type EventStore struct {
	ID            uint
	AggregateType string
	AggregateID   string
	EventType     string
	Payload       string
	Version       int64
	CreatedAt     time.Time
}

func NewEventStore(aggregateType, aggregateID, eventType, payload string, version int64) (*EventStore, error) {
	event := &EventStore{
		AggregateType: strings.TrimSpace(aggregateType),
		AggregateID:   strings.TrimSpace(aggregateID),
		EventType:     strings.TrimSpace(eventType),
		Payload:       strings.TrimSpace(payload),
		Version:       version,
		CreatedAt:     time.Now().UTC(),
	}

	if event.Version == 0 {
		event.Version = 1
	}

	if err := event.Validate(); err != nil {
		return nil, err
	}

	return event, nil
}

func (e *EventStore) Validate() error {
	if e.AggregateType == "" {
		return ErrEventAggregateTypeRequired
	}
	if e.AggregateID == "" {
		return ErrEventAggregateIDRequired
	}
	if e.EventType == "" {
		return ErrEventTypeRequired
	}
	if e.Payload == "" {
		return ErrEventPayloadRequired
	}
	if e.Version <= 0 {
		return ErrEventVersionInvalid
	}

	return nil
}

func (e *EventStore) NextVersion() int64 {
	return e.Version + 1
}
