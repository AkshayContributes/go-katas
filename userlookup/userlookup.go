package userlookup

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("user not found")

type ValidationError struct {
	Field  string
	Reason string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("invalid: {%v}, reason: {%v}", v.Field, v.Reason)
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
	if id <= 0 {
		return zero, &ValidationError{Field: "id", Reason: "must be positive"}
	}
	if user, found := s.localStorage[id]; found {
		return user, nil
	}

	return zero, fmt.Errorf("get user %d: %w", id, ErrNotFound)
}
