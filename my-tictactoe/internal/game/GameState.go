package game

const (
	StatusWaiting  = "waiting"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
)

type GameState struct {
	Board   [3][3]string          `json:"board"`
	Turn    PlayerSymbol          `json:"turn"`
	Winner  string                `json:"winner"`
	Status  string                `json:"status"`
	Players map[PlayerRole]string `json:"players"`
}

func NewGameState() GameState {
	return GameState{
		Status: StatusWaiting,
		Players: map[PlayerRole]string{
			PlayerRoleMoritz: string(PlayerSymbolX),
			PlayerRoleMia:    string(PlayerSymbolO),
		},
	}
}
