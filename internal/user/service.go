package user

import (
	"context"
	"net/mail"

	"golang.org/x/crypto/bcrypt"
)

type repository interface {
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetCredentialsByEmail(ctx context.Context, email string) (*Credentials, error)
	Create(ctx context.Context, email string, passwordHash []byte) (*User, error)
	AssignRole(ctx context.Context, userID int64, roleName string) error
}

type Service struct {
	repo repository
}

func NewService(repo *repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(ctx context.Context, email, password string) (*User, error) {
	email = normalizeEmail(email)

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, ErrInvalidEmail
	}
	if len(password) < 8 {
		return nil, ErrWeakPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// The repo returns ErrEmailTaken if the unique index on email is violated.
	return s.repo.Create(ctx, email, hash)
}

func (s *Service) GetCredentialsByEmail(ctx context.Context, email string) (*Credentials, error) {
	return s.repo.GetCredentialsByEmail(ctx, normalizeEmail(email))
}
