package transporthttp

import (
	"net/http"

	"github.com/Reable/market/internal/transport/http/response"
)

type RouteRegister interface {
	RegisterRoutes(mux *http.ServeMux)
}

func NewRouter(modules ...RouteRegister) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	for _, m := range modules {
		m.RegisterRoutes(mux)
	}

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	response.OK(w, map[string]string{
		"status": "ok",
		"data":   r.Proto,
	})
}
