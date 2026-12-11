package delivery

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Reable/market/internal/modules/user/domain"
	"github.com/Reable/market/internal/modules/user/usecase"
	"github.com/Reable/market/internal/transport/http/response"
)

type Handler struct {
	uc *usecase.UserUseCase
}

func NewHandler(uc *usecase.UserUseCase) *Handler {
	return &Handler{
		uc: uc,
	}
}

type registerRequest struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	PasswordConfirmed string `json:"password_confirmed"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req registerRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		response.Error(w, r, fmt.Errorf("error decoding body: %w", err))
		return
	}

	if req.Password != req.PasswordConfirmed {
		response.Error(w, r, fmt.Errorf("passwords do not match"))
		return
	}

	u, err := h.uc.Register(r.Context(), usecase.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.Created(w, toUserResponse(*u))
}

type userResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type listResponse struct {
	Users  []userResponse `json:"users"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := h.queryInt(r, "limit", 10)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	offset, err := h.queryInt(r, "offset", 0)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	users, err := h.uc.List(r.Context(), limit, offset)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	items := make([]userResponse, 0, len(users.Users))
	for _, u := range users.Users {
		items = append(items, toUserResponse(u))
	}

	response.OK(w, listResponse{
		Users:  items,
		Limit:  limit,
		Offset: offset,
	})
}

func toUserResponse(u domain.User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, Name: u.Name, CreatedAt: u.CreatedAt.UTC().Truncate(time.Second)}
}

func (h *Handler) queryInt(r *http.Request, key string, def int) (int, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def, nil
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}

	return i, nil
}
