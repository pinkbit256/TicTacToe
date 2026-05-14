package session

import (
	"my-tictactoe/internal/game"
	"sync"
)

type GameSession struct {
	Father   *game.Player
	Daughter *game.Player
	State    game.GameState
	Mutex    sync.Mutex
}

func NewGameSession() *GameSession {
	return &GameSession{
		Father: &game.Player{
			Role: game.PlayerRoleMoritz,
			Mark: game.PlayerMarkX,
		},
		Daughter: &game.Player{
			Role: game.PlayerRoleMia,
			Mark: game.PlayerMarkO,
		},
		State: game.NewGameState(),
	}
}

func (s *GameSession) Snapshot() game.GameState {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()

	return s.State
}
