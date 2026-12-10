package user

import (
	"fmt"
	"net/http"
)

type Deps struct {
	// DB *pgxpool.Pool
	// Log *slog.Logger, Cache *redis.Client ...
}

type Module struct {
	handler *http.Handler
}

func New(d Deps) *Module {
	return &Module{}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application-json")
		fmt.Fprintf(w, `{"status":"ok","proto":%q}`, r.Proto)
	})
}
