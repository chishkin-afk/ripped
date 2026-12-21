package user

import (
	"errors"
	"strings"
)

const (
	maxLenUsername = 64
	minLenUsername = 3
)

var (
	ErrInvalidUsername = errors.New("username is invalid")
)

type Username string

func (u Username) String() string {
	return string(u)
}

func (u Username) Norm() Username {
	trimmed := strings.TrimSpace(u.String())
	return Username(trimmed)
}

func (u Username) Validate() error {
	normalized := u.Norm()

	n := len([]rune(normalized))
	if n < minLenUsername || n > maxLenUsername {
		return ErrInvalidUsername
	}

	return nil
}
