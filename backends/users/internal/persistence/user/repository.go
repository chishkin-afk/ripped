package userpg

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/chishkin-afk/ripped/backends/users/internal/domain/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type updateFunc = func(user *user.User) error

type DB interface {
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
}

type Repository struct {
	log *slog.Logger
	db  DB
}

func New(log *slog.Logger, db DB) *Repository {
	return &Repository{
		log: log,
		db:  db,
	}
}

func (r *Repository) Save(ctx context.Context, usr *user.User) error {
	panic("empty")
}

func (r *Repository) GetByEmail(ctx context.Context, email user.Email) (*user.User, error) {
	panic("empty")
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	panic("empty")
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	panic("empty")
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, updFunc updateFunc) (*user.User, error) {
	panic("empty")
}
