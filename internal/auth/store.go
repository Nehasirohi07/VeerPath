package auth

import (
	"context"
	"strings"
	"sync"
)

type Repository interface {
	Create(ctx context.Context, user User) error
	GetByID(ctx context.Context, id string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
}

type MemoryStore struct {
	mu      sync.RWMutex
	users   map[string]User
	byEmail map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:   make(map[string]User),
		byEmail: make(map[string]string),
	}
}

func (s *MemoryStore) Create(_ context.Context, user User) error {
	if err := user.Validate(); err != nil {
		return err
	}

	emailKey := strings.ToLower(strings.TrimSpace(user.Email))
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.ID]; exists {
		return ErrAlreadyExist
	}
	if _, exists := s.byEmail[emailKey]; exists {
		return ErrAlreadyExist
	}

	user.Email = emailKey
	s.users[user.ID] = user
	s.byEmail[emailKey] = user.ID
	return nil
}

func (s *MemoryStore) GetByID(_ context.Context, id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func (s *MemoryStore) GetByEmail(_ context.Context, email string) (User, error) {
	emailKey := strings.ToLower(strings.TrimSpace(email))
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.byEmail[emailKey]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.users[id], nil
}
