package ws

import "my-tictactoe/internal/game"

const (
	MessageTypeConnected    = "join successfully"
	MessageTypeChooseSymbol = "symbol is selected successfully"
	MessageTypeMove         = "move successfully"
	MessageTypeRestart      = "restart successfully"
)

type ClientMessageType string

const (
	ChooseSymbol ClientMessageType = "Choose_Symbol"
	CellClick    ClientMessageType = "Cell_Click"
)

type ClientMessage struct {
	Type   ClientMessageType `json:"type"`
	Role   game.PlayerRole   `json:"role,omitempty"`
	Symbol game.PlayerSymbol `json:"symbol,omitempty"`
	Row    int               `json:"row,omitempty"`
	Col    int               `json:"col,omitempty"`
}

type OutgoingMessage struct {
	Type  string          `json:"type"`
	State *game.GameState `json:"state,omitempty"`
	Error string          `json:"error,omitempty"`
}
