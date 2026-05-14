package ws

import "my-tictactoe/internal/game"

type Client struct {
	Role game.PlayerRole
	Send chan OutgoingMessage
}

func NewClient(role game.PlayerRole) *Client {
	return &Client{
		Role: role,
		Send: make(chan OutgoingMessage, 8),
	}
}
