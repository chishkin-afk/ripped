package user

import (
	"time"
	"uuid"
)

type User struct {
	id        uuid.UUID
	email     Email
	username  Username
	dailyKcal uint
	createdAt time.Time
	updatedAt time.Time
}

func New(
	email Email,
	username Username,
) (*User, error) {
	email = email.Norm()
	if err := email.Validate(); err != nil {
		return nil, err
	}

	username = username.Norm()
	if err := username.Validate(); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &User{
		id:        uuid.New(),
		email:     email,
		username:  username,
		dailyKcal: 0,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func Restore(
	id uuid.UUID,
	email Email,
	username Username,
	dailyKcal uint,
	createdAt, updatedAt time.Time,
) *User {
	return &User{
		id:        id,
		email:     email,
		username:  username,
		dailyKcal: dailyKcal,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (u *User) SetUsername(newUsername Username) error {
	newUsername = newUsername.Norm()
	if err := newUsername.Validate(); err != nil {
		return err
	}

	u.username = newUsername
	u.updatedAt = time.Now().UTC()

	return nil
}

func (u *User) SetDailyKcal(value uint) {
	u.dailyKcal = value
	u.updatedAt = time.Now().UTC()
}

func (u *User) ID() uuid.UUID {
	return u.id
}

func (u *User) Email() Email {
	return u.email
}

func (u *User) Username() Username {
	return u.username
}

func (u *User) DailyKcal() uint {
	return u.dailyKcal
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}
