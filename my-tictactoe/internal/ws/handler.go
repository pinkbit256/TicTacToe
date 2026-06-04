package ws

import (
	"my-tictactoe/internal/game"
	"net/http"
	"sync"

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
	clients map[game.PlayerRole]*websocket.Conn
	mutex   sync.Mutex
}

func NewHandler(gameSession *session.GameSession) *Handler {
	return &Handler{
		session: gameSession,
		clients: map[game.PlayerRole]*websocket.Conn{},
	}
}

func (h *Handler) HandleConnection(c *gin.Context) {
	role := game.PlayerRole(c.Param("role"))
	if role != game.PlayerRoleMia && role != game.PlayerRoleMoritz {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "unknown player role",
		})
		return
	}

	// The request must be made by ws://localhost:8080/ws/connect/Moritz, not normal http form
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "could not upgrade websocket connection",
		})
		return
	}
	// guarantee the connection is close even the fronted doesn't send a disconnection message
	defer func() {
		h.removeClient(role, conn)
		conn.Close()
	}()

	h.addClient(role, conn)
	h.broadcastState()
	h.readMessages(conn, role)
}

func (h *Handler) addClient(role game.PlayerRole, conn *websocket.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if oldConn := h.clients[role]; oldConn != nil {
		oldConn.Close()
	}
	h.clients[role] = conn
}

func (h *Handler) removeClient(role game.PlayerRole, conn *websocket.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.clients[role] == conn {
		delete(h.clients, role)
	}
}

func (h *Handler) readMessages(conn *websocket.Conn, role game.PlayerRole) {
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
			h.writeError(conn, "only Mia can choose the symbol")
			return
		}

		if err := h.chooseSymbol(message.Symbol); err != nil {
			h.writeError(conn, err.Error())
			return
		}

		h.broadcastState()
	case ClientMakeMove:
		if err := h.makeMove(role, message.Row, message.Col); err != nil {
			h.writeError(conn, err.Error())
			return
		}

		h.broadcastState()
	case ClientRestartGame:
		h.restartGame()
		h.broadcastState()
	default:
		h.writeError(conn, "unknown message type")
	}
}

func (h *Handler) chooseSymbol(symbol game.PlayerSymbol) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	return h.session.State.ChooseSymbols(symbol)
}

func (h *Handler) makeMove(role game.PlayerRole, row int, col int) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	return h.session.State.MakeMove(role, row, col)
}

func (h *Handler) restartGame() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.session.State.Restart()
}

func (h *Handler) broadcastState() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for role, conn := range h.clients {
		if err := conn.WriteJSON(ServerMessage{
			Type:  ServerState,
			Role:  role,
			State: h.session.State,
		}); err != nil {
			delete(h.clients, role)
			conn.Close()
		}
	}
}

func (h *Handler) writeError(conn *websocket.Conn, message string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	conn.WriteJSON(ServerMessage{
		Type:  ServerError,
		Error: message,
	})
}
