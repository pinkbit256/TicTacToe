package ws

import (
	"net/http"

	"my-tictactoe/internal/session"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Handler struct {
	session *session.GameSession
}

func NewHandler(gameSession *session.GameSession) *Handler {
	return &Handler{
		session: gameSession,
	}
}

func (h *Handler) HandleConnection(c *gin.Context) {
	role := c.Param("role")

	// The request must be made by ws://localhost:8080/ws/connect/Moritz, not normal http form
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "could not upgrade websocket connection",
		})
		return
	}
	// guarantee the connection is close even the fronted doesn't send a disconnection message
	defer conn.Close()

	conn.WriteJSON(gin.H{
		"type": MessageTypeConnected,
		"role": role,
	})

	// block here to read messages from the frontend
	for {
		var message IncomingMessage

		if err := conn.ReadJSON(&message); err != nil {
			return
		}

		h.handleMessage(role, message)
	}

}

func (h *Handler) handleMessage(role string, message IncomingMessage) {

}
