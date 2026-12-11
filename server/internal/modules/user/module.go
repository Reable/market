package user

import (
	"log/slog"
	"net/http"

	"github.com/Reable/market/internal/modules/user/delivery"
	"github.com/Reable/market/internal/modules/user/repository"
	"github.com/Reable/market/internal/modules/user/usecase"
	"github.com/Reable/market/internal/platform/hasher"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct {
	DB  *pgxpool.Pool
	Log *slog.Logger
	//Cache *redis.Client ...
}

type Module struct {
	handler *delivery.Handler
}

func New(d Deps) *Module {
	repo := repository.NewUserRepository(d.DB)
	uc := usecase.NewUseCaseUser(repo, hasher.NewBcrypt())
	h := delivery.NewHandler(uc)

	return &Module{
		handler: h,
	}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", m.handler.List)
	mux.HandleFunc("POST /users/register", m.handler.Register)
}
