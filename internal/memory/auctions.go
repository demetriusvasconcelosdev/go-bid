package memory

import (
	"go-bid/internal/application"
	"go-bid/internal/domain"
	"slices"
	"sync"
)

type Store struct {
	mu   sync.RWMutex
	data map[string]domain.Auction
}

func New() *Store                           { return &Store{data: make(map[string]domain.Auction)} }
func clone(a domain.Auction) domain.Auction { a.History = slices.Clone(a.History); return a }
func (s *Store) Add(a domain.Auction) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[a.ID]; ok {
		return application.ErrExists
	}
	s.data[a.ID] = clone(a)
	return nil
}
func (s *Store) Get(id string) (domain.Auction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data[id]
	if !ok {
		return domain.Auction{}, application.ErrMissing
	}
	return clone(a), nil
}
func (s *Store) Update(id string, change func(*domain.Auction) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.data[id]
	if !ok {
		return application.ErrMissing
	}
	snapshot := clone(a)
	if err := change(&snapshot); err != nil {
		return err
	}
	s.data[id] = clone(snapshot)
	return nil
}
