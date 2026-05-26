package game

const (
	StatusWaiting  = "waiting"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
)

type GameState struct {
	Board  [3][3]string
	Turn   PlayerSymbol
	Winner string
	Status string
}

func NewGameState() GameState {
	return GameState{
		Status: StatusWaiting,
	}
}
