package usecase

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Reable/market/internal/apperr"
	"github.com/Reable/market/internal/modules/user/domain"
	"github.com/Reable/market/internal/modules/user/repository"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type UserUseCase struct {
	repo   *repository.UserRepository
	hasher PasswordHasher
}

func NewUseCaseUser(repo *repository.UserRepository, hasher PasswordHasher) *UserUseCase {
	return &UserUseCase{
		repo:   repo,
		hasher: hasher,
	}
}

type PasswordHasher interface {
	Hash(password string) (string, error)
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

func (uc *UserUseCase) Register(ctx context.Context, in RegisterInput) (*domain.User, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Password = strings.TrimSpace(in.Password)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))

	if err := validateRegister(in); err != nil {
		return nil, err
	}

	hash, err := uc.hasher.Hash(in.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &domain.User{
		Name:         in.Name,
		Email:        in.Email,
		PasswordHash: hash,
	}

	if err = uc.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}

func validateRegister(in RegisterInput) error {
	switch {
	case in.Name == "":
		return fmt.Errorf("name are required: %w", apperr.ErrValidation)
	case len(in.Name) > 100:
		return fmt.Errorf("name is too long: %w", apperr.ErrValidation)
	}

	if _, err := mail.ParseAddress(in.Email); err != nil {
		return fmt.Errorf("invalid email: %w", apperr.ErrValidation)
	}
	if n := len(in.Password); n < 8 || n > 72 {
		return fmt.Errorf("password must be 8-72 characters: %w", apperr.ErrValidation)
	}
	return nil
}

type ListResult struct {
	Users []domain.User
}

func (u *UserUseCase) List(ctx context.Context, limit int, offset int) (*ListResult, error) {
	if limit <= 0 {
		limit = defaultLimit
	}

	if limit > maxLimit {
		limit = maxLimit
	}

	if offset < 0 {
		offset = 0
	}

	users, err := u.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("use case user: list: %w", err)
	}

	return &ListResult{Users: users}, nil
}
