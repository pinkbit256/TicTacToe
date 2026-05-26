package ws

import (
	"encoding/json"
	"fmt"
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
		var message ClientMessage

		// convert the client message to a go struct
		if err := conn.ReadJSON(&message); err != nil {
			return
		}

		h.handleMessage(conn, role, message)
	}

}

//type ClientMessage = {
//type: MessageType;
//role: PlayerRole;
//symbol?:BoardCell;
//row?: number;
//col?:number
//}

func (h *Handler) handleMessage(conn *websocket.Conn, role string, message ClientMessage) {
	fmt.Println("handleMessage")
	// allow daughter to choose select the symbol
	if message.Type == ChooseSymbol && role == "Mia" {
		fmt.Println("start choose symbol logic")
		// check which symbol mia choose and initiate Moritz the opposite
		var miaSymbol game.PlayerSymbol
		var moritzSymbol game.PlayerSymbol
		if message.Symbol == game.PlayerSymbolX {
			miaSymbol = game.PlayerSymbolX
			moritzSymbol = game.PlayerSymbolO
		} else {
			miaSymbol = game.PlayerSymbolO
			moritzSymbol = game.PlayerSymbolX
		}

		var playerMia = game.Player{
			Role:   game.PlayerRoleMia,
			Symbol: miaSymbol,
		}

		var playerMoritz = game.Player{
			Role:   game.PlayerRoleMoritz,
			Symbol: moritzSymbol,
		}
		h.session.Daughter = &playerMia
		h.session.Father = &playerMoritz
		conn.WriteJSON(gin.H{
			"type": MessageTypeChooseSymbol,
			"role": game.PlayerRoleMia,
		})
	} else {
		fmt.Println("make a move")
	}
	jsondata, err := json.Marshal(h.session)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Print(string(jsondata))

}
