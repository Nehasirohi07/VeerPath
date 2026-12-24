package veteran

import (
	"context"
	"sync"
	"time"
)

type Repository interface {
	Create(ctx context.Context, p Profile) error
	GetByID(ctx context.Context, id string) (Profile, error)
	UpdateConsent(ctx context.Context, id string, allowed bool, updatedAt time.Time) (Profile, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	profiles map[string]Profile
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		profiles: make(map[string]Profile),
	}
}

func (s *MemoryStore) Create(_ context.Context, p Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.profiles[p.ID]; exists {
		return ErrAlreadyExist
	}

	s.profiles[p.ID] = p
	return nil
}

func (s *MemoryStore) GetByID(_ context.Context, id string) (Profile, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.profiles[id]
	if !ok {
		return Profile{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) UpdateConsent(_ context.Context, id string, allowed bool, updatedAt time.Time) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.profiles[id]
	if !ok {
		return Profile{}, ErrNotFound
	}
	p.Consent = Consent{
		AIProcessingAllowed: allowed,
		UpdatedAt:           updatedAt,
	}

	p.UpdatedAt = updatedAt
	s.profiles[id] = p
	return p, nil

}
