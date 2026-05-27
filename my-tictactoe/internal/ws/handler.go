package ws

import (
	"my-tictactoe/internal/game"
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
	role := game.PlayerRole(c.Param("role"))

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

	conn.WriteJSON(ServerMessage{
		Type:  ServerState,
		Role:  role,
		State: h.session.State,
	})

	// block here to read messages from the frontend
	for {
		var message ClientMessage

		// convert the client message to a go struct
		if err := conn.ReadJSON(&message); err != nil {
			return
		}

		h.handleMessage(conn, role, message)
	}

}

func (h *Handler) handleMessage(conn *websocket.Conn, role game.PlayerRole, message ClientMessage) {
	switch message.Type {
	case ClientChooseSymbol:
		if role != game.PlayerRoleMia {
			writeError(conn, "only Mia can choose the symbol")
			return
		}

		var miaSymbol game.PlayerSymbol
		var moritzSymbol game.PlayerSymbol
		switch message.Symbol {
		case game.PlayerSymbolX:
			miaSymbol = game.PlayerSymbolX
			moritzSymbol = game.PlayerSymbolO
		case game.PlayerSymbolO:
			miaSymbol = game.PlayerSymbolO
			moritzSymbol = game.PlayerSymbolX
		default:
			writeError(conn, "symbol must be X or O")
			return
		}

		h.session.State.Players[game.PlayerRoleMia] = string(miaSymbol)
		h.session.State.Players[game.PlayerRoleMoritz] = string(moritzSymbol)
		h.session.State.Status = game.StatusPlaying
		h.session.State.Turn = game.PlayerSymbolX

		conn.WriteJSON(ServerMessage{
			Type:  ServerState,
			State: h.session.State,
		})
	case ClientMakeMove:
		writeError(conn, "make_move is not implemented yet")
	case ClientRestartGame:
		writeError(conn, "restart_game is not implemented yet")
	default:
		writeError(conn, "unknown message type")
	}
}

func writeError(conn *websocket.Conn, message string) {
	conn.WriteJSON(ServerMessage{
		Type:  ServerError,
		Error: message,
	})
}
