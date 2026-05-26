package game

type PlayerRole string

type PlayerSymbol string

const (
	PlayerRoleMoritz PlayerRole = "Moritz"
	PlayerRoleMia    PlayerRole = "Mia"

	PlayerSymbolX PlayerSymbol = "X"
	PlayerSymbolO PlayerSymbol = "O"
)

type Player struct {
	Role   PlayerRole
	Symbol PlayerSymbol
}
