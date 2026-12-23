package userlookup

import (
	"errors"
	"testing"
)

func TestValidationError(t *testing.T) {
	store := NewStore(map[int]User{1: {ID: 1, Name: "John"}, 2: {ID: 2, Name: "Doe"}, 3: {ID: 3, Name: "Didly"}, 4: {ID: 4, Name: "Didler"}})
	svc := &Service{store: store}
	tests := []struct {
		name string
		id   int
	}{
		{"zero id", 0},
		{"negative id", -1},
	}

	for _, tt := range tests {
		var ve *ValidationError
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Lookup(tt.id)
			if !errors.As(err, &ve) {
				t.Fatalf("expected error *ValidationError, got: %v", err)
			}
			if ve.Field != "id" {
				t.Fatalf("expected field %v, got: %v", "id", ve.Field)
			}

			if ve.Reason != "must be positive" {
				t.Fatalf("expected reason %v, got: %v", "must be positive", ve.Reason)
			}
		})
	}
}

func TestErrNotFound(t *testing.T) {
	store := NewStore(map[int]User{1: {ID: 1, Name: "John"}, 2: {ID: 2, Name: "Doe"}, 3: {ID: 3, Name: "Didly"}, 4: {ID: 4, Name: "Didler"}})
	tests := []struct {
		name     string
		id       int
		wantErr  error
		wantUser User
	}{
		{"user found", 1, nil, User{ID: 1, Name: "John"}},
		{"user not found", 111, ErrNotFound, User{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := store.Get(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if user != tt.wantUser {
				t.Fatalf("expected user %v, got %v", tt.wantUser, user)
			}
		})
	}

}
