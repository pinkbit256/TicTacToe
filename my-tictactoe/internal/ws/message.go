package ws

import "my-tictactoe/internal/game"

const (
	ClientChooseSymbol = "choose_symbol"
	ClientMakeMove     = "make_move"
	ClientRestartGame  = "restart_game"

	ServerState = "state"
	ServerError = "error"
)

type ClientMessage struct {
	Type   string            `json:"type"`
	Symbol game.PlayerSymbol `json:"symbol,omitempty"`
	Row    int               `json:"row,omitempty"`
	Col    int               `json:"col,omitempty"`
}

type ServerMessage struct {
	Type  string          `json:"type"`
	Role  game.PlayerRole `json:"role,omitempty"`
	State game.GameState  `json:"state,omitempty"`
	Error string          `json:"error,omitempty"`
}
