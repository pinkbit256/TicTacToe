package main

import (
	"my-tictactoe/internal/session"
	"my-tictactoe/internal/ws"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// default with log functionality: print every request to terminal
	server := gin.Default()
	gameSession := session.NewGameSession()
	wsHandler := ws.NewHandler(gameSession)

	server.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello Gin!",
		})
	})
	// :role use the name
	server.GET("/ws/connect/:role", wsHandler.HandleConnection)
	server.Static("/assets", "./web/dist/assets")
	server.Static("/images", "./web/dist/images")
	server.NoRoute(func(c *gin.Context) {
		c.File("./web/dist/index.html")
	})

	// read env variable called PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server.Run(":" + port)
}
