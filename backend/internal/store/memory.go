package store

import (
	"fmt"
	"sync"

	"github.com/indico/ott-integration-service/internal/model"
)

type Store struct {
	mu      sync.RWMutex
	records map[string]*model.SubscriptionRecord
}

func New() *Store {
	return &Store{records: make(map[string]*model.SubscriptionRecord)}
}

func (s *Store) Upsert(r *model.SubscriptionRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *r
	s.records[r.Code] = &cp
}

// Get returns a copy of the record keyed by the 6-char activation code.
func (s *Store) Get(code string) (model.SubscriptionRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.records[code]
	if !ok {
		return model.SubscriptionRecord{}, false
	}
	return *r, true
}

// Update runs mutate under write lock so callers cannot race on the pointer.
func (s *Store) Update(code string, mutate func(*model.SubscriptionRecord)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.records[code]
	if !ok {
		return fmt.Errorf("record %q not found", code)
	}
	mutate(r)
	return nil
}

func (s *Store) Exists(code string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.records[code]
	return ok
}
