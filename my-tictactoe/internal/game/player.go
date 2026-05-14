package game

type PlayerRole string

type PlayerMark string

const (
	PlayerRoleMoritz PlayerRole = "Moritz"
	PlayerRoleMia    PlayerRole = "Mia"

	PlayerMarkX PlayerMark = "X"
	PlayerMarkO PlayerMark = "O"
)

type Player struct {
	Role PlayerRole
	Mark PlayerMark
}
