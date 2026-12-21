package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmail_Norm(t *testing.T) {
	tests := []struct {
		name  string
		email Email
		want  Email
	}{
		{name: "normalized", email: "user@example.com", want: "user@example.com"},
		{name: "uppercase", email: "USER@EXAMPLE.COM", want: "user@example.com"},
		{name: "surrounding whitespace", email: " \tUser@Example.COM\n", want: "user@example.com"},
		{name: "empty", email: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.email.Norm())
		})
	}
}

func TestEmail_Validate(t *testing.T) {
	tests := []struct {
		name    string
		email   Email
		wantErr error
	}{
		{name: "valid", email: "user@example.com"},
		{name: "normalized before validation", email: " \tUSER@EXAMPLE.COM\n"},
		{name: "subdomain and tag", email: "user+tag@mail.example.com"},
		{name: "empty", wantErr: ErrInvalidEmail},
		{name: "whitespace", email: " \t\n", wantErr: ErrInvalidEmail},
		{name: "missing at sign", email: "user.example.com", wantErr: ErrInvalidEmail},
		{name: "missing local part", email: "@example.com", wantErr: ErrInvalidEmail},
		{name: "missing domain", email: "user@", wantErr: ErrInvalidEmail},
		{name: "multiple at signs", email: "user@@example.com", wantErr: ErrInvalidEmail},
		{name: "internal whitespace", email: "user name@example.com", wantErr: ErrInvalidEmail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.email.Validate()
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestEmail_String(t *testing.T) {
	email := Email(" User@Example.COM ")

	assert.Equal(t, " User@Example.COM ", email.String())
}
