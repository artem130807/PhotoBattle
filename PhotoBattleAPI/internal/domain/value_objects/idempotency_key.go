package value_objects

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

const idempotencyKeyMaxLength = 128

var ErrInvalidIdempotencyKey = errors.New("invalid idempotency key")

type IdempotencyKey string

func NewIdempotencyKey(value string) (IdempotencyKey, error) {
	if value == "" || len(value) > idempotencyKeyMaxLength {
		return "", ErrInvalidIdempotencyKey
	}
	return IdempotencyKey(value), nil
}

func GenerateIdempotencyKey() (IdempotencyKey, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return IdempotencyKey(hex.EncodeToString(b)), nil
}

func (k IdempotencyKey) String() string {
	return string(k)
}

func EnsureIdempotencyKey(value IdempotencyKey) (IdempotencyKey, error) {
	if value == "" {
		return GenerateIdempotencyKey()
	}

	return NewIdempotencyKey(value.String())
}
