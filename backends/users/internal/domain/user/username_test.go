package user

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsername_Norm(t *testing.T) {
	tests := []struct {
		name     string
		username Username
		want     Username
	}{
		{name: "normalized", username: "User", want: "User"},
		{name: "surrounding whitespace", username: " \tUser\n", want: "User"},
		{name: "unicode whitespace", username: "\u2003User\u00a0", want: "User"},
		{name: "internal whitespace and case preserved", username: " User Name ", want: "User Name"},
		{name: "empty", username: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.username.Norm())
		})
	}
}

func TestUsername_Validate(t *testing.T) {
	tests := []struct {
		name     string
		username Username
		wantErr  error
	}{
		{name: "valid", username: "User"},
		{name: "minimum length", username: "abc"},
		{name: "maximum length", username: Username(strings.Repeat("a", 64))},
		{name: "normalized before validation", username: " \tabc\n"},
		{name: "unicode minimum length", username: "юзер"},
		{name: "unicode maximum length", username: Username(strings.Repeat("я", 64))},
		{name: "empty", wantErr: ErrInvalidUsername},
		{name: "whitespace", username: " \t\n", wantErr: ErrInvalidUsername},
		{name: "below minimum", username: "ab", wantErr: ErrInvalidUsername},
		{name: "below minimum after normalization", username: " ab ", wantErr: ErrInvalidUsername},
		{name: "above maximum", username: Username(strings.Repeat("a", 65)), wantErr: ErrInvalidUsername},
		{name: "unicode below minimum", username: "яя", wantErr: ErrInvalidUsername},
		{name: "unicode above maximum", username: Username(strings.Repeat("я", 65)), wantErr: ErrInvalidUsername},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.username.Validate()
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestUsername_String(t *testing.T) {
	username := Username(" User Name ")

	assert.Equal(t, " User Name ", username.String())
}
