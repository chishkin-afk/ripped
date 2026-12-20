package redisclient

import (
	"errors"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
)

var (
	ErrInvalidCacheConfig = errors.New("config")
)

func NewClient(cfg *config.Cache) 
