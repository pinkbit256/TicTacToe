package main

import (
	"my-tictactoe/internal/session"
	"my-tictactoe/internal/ws"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	gameSession := session.NewGameSession()
	wsHandler := ws.NewHandler(gameSession)

	server.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello Gin!",
		})
	})
	// TODO： when create the session, user are allowed to choose the symbol
	// :role use the name
	server.GET("/ws/connect/:role", wsHandler.HandleConnection)

	server.Run(":8080")
}
