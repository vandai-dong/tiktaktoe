package memory

import (
	"sync"
	"time"

	"github.com/vandai-dong/tiktaktoe/internal/engine"
	"github.com/vandai-dong/tiktaktoe/internal/service"
)

type entry struct {
	mu      sync.Mutex
	game    *engine.Game
	expires time.Time
}

type Store struct {
	mu       sync.RWMutex
	games    map[string]*entry
	ttl      time.Duration
	capacity int
}

func New(ttl time.Duration) *Store { return NewWithCapacity(ttl, 10000) }

func NewWithCapacity(ttl time.Duration, capacity int) *Store {
	return &Store{capacity: capacity, games: make(map[string]*entry), ttl: ttl}
}

func (s *Store) Insert(g *engine.Game) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.games) >= s.capacity {
		return service.ErrFull
	}
	s.games[g.ID] = &entry{game: g, expires: time.Now().Add(s.ttl)}
	return nil
}

func (s *Store) Update(id string, change func(*engine.Game) error) (*engine.Game, error) {
	s.mu.RLock()
	e := s.games[id]
	s.mu.RUnlock()
	if e == nil {
		return nil, service.ErrNotFound
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !time.Now().Before(e.expires) {
		return nil, service.ErrNotFound
	}
	next := e.game.Clone()
	if err := change(next); err != nil {
		return nil, err
	}
	e.game = next
	e.expires = time.Now().Add(s.ttl)
	return next.Clone(), nil
}

// Skip busy games so a slow turn never stalls the registry.
func (s *Store) Sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for id, e := range s.games {
		if e.mu.TryLock() {
			if !now.Before(e.expires) {
				delete(s.games, id)
			}
			e.mu.Unlock()
		}
	}
}
