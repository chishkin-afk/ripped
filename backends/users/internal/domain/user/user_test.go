package user

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_Valid(t *testing.T) {
	before := time.Now().UTC()

	u, err := New(" \tUSER@EXAMPLE.COM\n", " \tUser Name\n")

	after := time.Now().UTC()
	require.NoError(t, err)
	require.NotNil(t, u)
	assert.NotEqual(t, uuid.Nil(), u.ID())
	assert.Equal(t, Email("user@example.com"), u.Email())
	assert.Equal(t, Username("User Name"), u.Username())
	assert.Zero(t, u.DailyKcal())
	assert.Equal(t, u.CreatedAt(), u.UpdatedAt())
	assert.Equal(t, time.UTC, u.CreatedAt().Location())
	assert.GreaterOrEqual(t, u.CreatedAt().Compare(before), 0)
	assert.LessOrEqual(t, u.CreatedAt().Compare(after), 0)

	other, err := New("user@example.com", "User Name")
	require.NoError(t, err)
	require.NotNil(t, other)
	assert.NotEqual(t, u.ID(), other.ID())
}

func TestNew_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		email    Email
		username Username
		wantErr  error
	}{
		{name: "invalid email", email: "invalid", username: "User", wantErr: ErrInvalidEmail},
		{name: "empty email", username: "User", wantErr: ErrInvalidEmail},
		{name: "empty username", email: "user@example.com", wantErr: ErrInvalidUsername},
		{name: "short username after normalization", email: "user@example.com", username: " ab ", wantErr: ErrInvalidUsername},
		{name: "long username", email: "user@example.com", username: Username(strings.Repeat("a", 65)), wantErr: ErrInvalidUsername},
		{name: "email validated first", email: "invalid", username: "ab", wantErr: ErrInvalidEmail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := New(tt.email, tt.username)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, u)
		})
	}
}

func TestRestore(t *testing.T) {
	id := uuid.New()
	email := Email("User@Example.COM")
	username := Username(" User ")
	createdAt := time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	u := Restore(id, email, username, 2000, createdAt, updatedAt)

	require.NotNil(t, u)
	assert.Equal(t, id, u.ID())
	assert.Equal(t, email, u.Email())
	assert.Equal(t, username, u.Username())
	assert.Equal(t, uint(2000), u.DailyKcal())
	assert.Equal(t, createdAt, u.CreatedAt())
	assert.Equal(t, updatedAt, u.UpdatedAt())
}

func TestUser_SetUsername_Valid(t *testing.T) {
	createdAt := time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)
	u := Restore(uuid.New(), "user@example.com", "Old Name", 2000, createdAt, createdAt)
	original := *u
	before := time.Now().UTC()

	err := u.SetUsername(" \tNew Name\n")

	after := time.Now().UTC()
	require.NoError(t, err)
	assert.Equal(t, Username("New Name"), u.Username())
	assert.Equal(t, original.ID(), u.ID())
	assert.Equal(t, original.Email(), u.Email())
	assert.Equal(t, original.DailyKcal(), u.DailyKcal())
	assert.Equal(t, original.CreatedAt(), u.CreatedAt())
	assert.True(t, u.UpdatedAt().After(original.UpdatedAt()))
	assert.Equal(t, time.UTC, u.UpdatedAt().Location())
	assert.GreaterOrEqual(t, u.UpdatedAt().Compare(before), 0)
	assert.LessOrEqual(t, u.UpdatedAt().Compare(after), 0)
}

func TestUser_SetUsername_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		username Username
	}{
		{name: "empty"},
		{name: "whitespace", username: " \t\n"},
		{name: "short after normalization", username: " ab "},
		{name: "long", username: Username(strings.Repeat("a", 65))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdAt := time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)
			u := Restore(uuid.New(), "user@example.com", "Old Name", 2000, createdAt, createdAt.Add(time.Hour))
			original := *u

			err := u.SetUsername(tt.username)

			require.ErrorIs(t, err, ErrInvalidUsername)
			assert.Equal(t, original, *u)
		})
	}
}

func TestUser_SetDailyKcal(t *testing.T) {
	tests := []struct {
		name  string
		value uint
	}{
		{name: "positive", value: 2500},
		{name: "zero", value: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdAt := time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)
			u := Restore(uuid.New(), "user@example.com", "User", 2000, createdAt, createdAt)
			original := *u
			before := time.Now().UTC()

			u.SetDailyKcal(tt.value)

			after := time.Now().UTC()
			assert.Equal(t, tt.value, u.DailyKcal())
			assert.Equal(t, original.ID(), u.ID())
			assert.Equal(t, original.Email(), u.Email())
			assert.Equal(t, original.Username(), u.Username())
			assert.Equal(t, original.CreatedAt(), u.CreatedAt())
			assert.True(t, u.UpdatedAt().After(original.UpdatedAt()))
			assert.Equal(t, time.UTC, u.UpdatedAt().Location())
			assert.GreaterOrEqual(t, u.UpdatedAt().Compare(before), 0)
			assert.LessOrEqual(t, u.UpdatedAt().Compare(after), 0)
		})
	}
}
