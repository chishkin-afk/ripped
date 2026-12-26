package services

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/chishkin-afk/ripped/backends/users/internal/application/dtos"
	"github.com/chishkin-afk/ripped/backends/users/internal/domain/user"
)

type userPersistence interface {
	Save(ctx context.Context, usr *user.User) error
	GetByEmail(ctx context.Context, email user.Email) (*user.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*user.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Update(ctx context.Context, id uuid.UUID, updFunc func(user *user.User) error) (*user.User, error)
}

type userCache interface {
	SaveCode(ctx context.Context, code string, email user.Email) error
	VerifyAndConsume(ctx context.Context, code string, email user.Email) error
	Save(ctx context.Context, usr *user.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	log             *slog.Logger
	userPersistence userPersistence
	userCache       userCache
}

func New(
	log *slog.Logger,
	userPersistence userPersistence,
	userCache userCache,
) *Service {
	return &Service{
		log:             log,
		userPersistence: userPersistence,
		userCache:       userCache,
	}
}

func (s *Service) Register(ctx context.Context, req *dtos.Register) (*dtos.Message, error) {
	panic("not implemented")
}

func (s *Service) GetCode(ctx context.Context, req *dtos.GetCode) (*dtos.Message, error) {
	panic("not implemented")
}

func (s *Service) Verify(ctx context.Context, req *dtos.Verify) (*dtos.Token, error) {
	panic("not implemented")
}

func (s *Service) GetSelf(ctx context.Context) (*dtos.User, error) {
	panic("not implemented")
}

func (s *Service) Update(ctx context.Context, req *dtos.Update) (*dtos.User, error) {
	panic("not implemented")
}
