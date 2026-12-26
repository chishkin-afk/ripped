package dtos

import (
	"time"
	"uuid"
)

type Message struct {
	Msg string `json:"msg"`
}

type Token struct {
	Token string `json:"token"`
}

type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	DailyKcal uint      `json:"dailyKcal"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Error struct {
	Err string `json:"err"`
}
