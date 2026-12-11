package domain

import (
	"fmt"

	"github.com/Reable/market/internal/apperr"
)

var (
	ErrEmailTaken = fmt.Errorf("email already taken: %w", apperr.ErrConflict)
)
