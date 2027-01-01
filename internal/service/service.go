package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"github.com/vandai-dong/tiktaktoe/internal/engine"
)

var ErrNotFound = errors.New("game not found")
var ErrFull = errors.New("game capacity reached")
var ErrInternal = errors.New("could not create a game")

// Repository owns stored games. Update serializes a transition for one ID,
// commits only on success and returns an independent snapshot.
type Repository interface {
	Insert(*engine.Game) error
	Update(string, func(*engine.Game) error) (*engine.Game, error)
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }
func (s *Service) Create(settings engine.Settings) (*engine.Game, error) {
	id, err := newID()
	if err != nil {
		return nil, ErrInternal
	}
	g, err := engine.New(id, settings)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Insert(g.Clone()); err != nil {
		return nil, err
	}
	return g, nil
}
func (s *Service) Move(id string, row, col int) (*engine.Game, error) {
	return s.repo.Update(id, func(g *engine.Game) error { return g.Move(row, col) })
}
func (s *Service) ComputerMove(id string) (*engine.Game, error) {
	return s.repo.Update(id, (*engine.Game).ComputerMove)
}
func (s *Service) Restart(id string) (*engine.Game, error) {
	return s.repo.Update(id, func(g *engine.Game) error { g.Restart(); return nil })
}
func newID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// Current lets a client reconcile a lost response without replaying a move.
func (s *Service) Current(id string) (*engine.Game, error) {
	return s.repo.Update(id, func(*engine.Game) error { return nil })
}
