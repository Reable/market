package domain

import (
	"context"
	"time"
)

type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserResponse interface {
	Create(ctx context.Context, u *User) error
	List(ctx context.Context, limit, offset int) ([]User, error)
}
