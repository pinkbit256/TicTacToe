package session

import (
	"my-tictactoe/internal/game"
	"sync"
)

type GameSession struct {
	State game.GameState
	Mutex sync.Mutex
}

func NewGameSession() *GameSession {
	return &GameSession{
		State: game.NewGameState(),
	}
}

func (s *GameSession) Snapshot() game.GameState {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	return s.State
}
