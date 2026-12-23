package userlookup

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

var ErrNotFound = errors.New("user not found")

type ValidationError struct {
	Field  string
	Reason string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("invalid: %v, reason: %v", v.Field, v.Reason)
}

type User struct {
	ID   int
	Name string
}

type Store struct {
	localStorage map[int]User
}

func NewStore(m map[int]User) *Store {
	return &Store{localStorage: m}
}

func (s *Store) Get(id int) (User, error) {
	var zero User

	if user, found := s.localStorage[id]; found {
		return user, nil
	}

	return zero, fmt.Errorf("get user %d: %w", id, ErrNotFound)
}

type Service struct {
	store *Store
}

func (svc *Service) Lookup(id int) (User, error) {
	if id <= 0 {
		return User{}, &ValidationError{Field: "id", Reason: "must be positive"}
	}
	user, err := svc.store.Get(id)
	if err != nil {
		return User{}, fmt.Errorf("lookup user: %w", err)
	}
	return user, nil
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be a number", http.StatusBadRequest)
		return
	}

	user, err := h.svc.Lookup(id)
	var ve *ValidationError

	switch {
	case err == nil:
		json.NewEncoder(w).Encode(user)
	case errors.As(err, &ve):
		http.Error(w, ve.Error(), http.StatusBadRequest)
	case errors.Is(err, ErrNotFound):
		http.Error(w, "user not found", http.StatusNotFound)
	default:
		log.Printf("get user %d: %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
