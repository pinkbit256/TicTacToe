package game

const (
	StatusWaiting  = "waiting"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
)

type GameState struct {
	Board  [3][3]string
	Turn   PlayerMark
	Winner string
	Status string
}

func NewGameState() GameState {
	return GameState{
		Turn:   PlayerMarkX,
		Status: StatusWaiting,
	}
}
