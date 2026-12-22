package providers

import (
	"fmt"
	"io"
)

type ghPatProviderImpl struct {
	token string
}

type ErrEmptyToken struct{}

func (e ErrEmptyToken) Error() string {
	return "GitHub PAT is empty"
}

func NewGhPatProvider(pat string) (*ghPatProviderImpl, error) {
	return &ghPatProviderImpl{
		token: pat,
	}, nil
}

// Format keeps the token out of any formatted output, whatever the verb.
func (t *ghPatProviderImpl) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, "GhPatProvider{}")
}

func (t *ghPatProviderImpl) GetToken() (string, error) {
	if t.token == "" {
		return "", ErrEmptyToken{}
	}
	return t.token, nil
}
