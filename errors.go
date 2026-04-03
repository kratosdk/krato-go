package krato

import (
	"errors"
	"fmt"
)

var ErrStreamNotExhausted = errors.New("krato: stream not yet exhausted, call Next() until it returns false")

type BudgetExceededError struct {
	Used  int64
	Limit int64
	Cap   int64
}

func (e *BudgetExceededError) Error() string {
	return fmt.Sprintf("krato: budget exceeded: used=%d, limit=%d, cap=%d", e.Used, e.Limit, e.Cap)
}

type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("krato: auth error: %s", e.Message)
}

type ProviderError struct {
	Provider string
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("krato: unknown provider: %s", e.Provider)
}
