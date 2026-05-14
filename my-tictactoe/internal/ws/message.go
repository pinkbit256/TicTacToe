package ws

import "my-tictactoe/internal/game"

const (
	MessageTypeConnected = "connected"
	MessageTypeJoin      = "join"
	MessageTypeMove      = "move"
	MessageTypeRestart   = "restart"
	MessageTypeState     = "state"
	MessageTypeError     = "error"
)

type IncomingMessage struct {
	Type string          `json:"type"`
	Role game.PlayerRole `json:"role,omitempty"`
	Row  int             `json:"row,omitempty"`
	Col  int             `json:"col,omitempty"`
}

type OutgoingMessage struct {
	Type  string          `json:"type"`
	State *game.GameState `json:"state,omitempty"`
	Error string          `json:"error,omitempty"`
}
