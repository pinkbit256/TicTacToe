package game

import "fmt"

const (
	StatusWaiting  = "waiting"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
)

type GameState struct {
	Board   [3][3]string          `json:"board"`
	Turn    PlayerRole            `json:"turn"`
	Winner  string                `json:"winner"`
	Status  string                `json:"status"`
	Players map[PlayerRole]string `json:"players"`
}

func NewGameState() GameState {
	return GameState{
		Status: StatusWaiting,
		Turn:   PlayerRoleMia,
		Players: map[PlayerRole]string{
			PlayerRoleMoritz: string(PlayerSymbolX),
			PlayerRoleMia:    string(PlayerSymbolO),
		},
	}
}

func (s *GameState) ChooseSymbols(miaSymbol PlayerSymbol) error {
	var moritzSymbol PlayerSymbol
	switch miaSymbol {
	case PlayerSymbolX:
		moritzSymbol = PlayerSymbolO
	case PlayerSymbolO:
		moritzSymbol = PlayerSymbolX
	default:
		return fmt.Errorf("symbol must be X or O")
	}

	s.Players[PlayerRoleMia] = string(miaSymbol)
	s.Players[PlayerRoleMoritz] = string(moritzSymbol)
	s.Status = StatusPlaying
	s.Winner = ""
	s.Turn = s.roleWithSymbol(PlayerSymbolX)
	return nil
}

func (s *GameState) MakeMove(role PlayerRole, row int, col int) error {
	if s.Status != StatusPlaying {
		return fmt.Errorf("game is not playing")
	}
	if role != s.Turn {
		return fmt.Errorf("it is not your turn")
	}
	if row < 0 || row >= 3 || col < 0 || col >= 3 {
		return fmt.Errorf("move is outside the board")
	}
	if s.Board[row][col] != "" {
		return fmt.Errorf("cell is already occupied")
	}

	symbol := s.Players[role]
	if symbol == "" {
		return fmt.Errorf("player symbol is not set")
	}

	s.Board[row][col] = symbol
	if s.hasWinner(symbol) {
		s.Winner = symbol
		s.Status = StatusFinished
		return nil
	}
	if s.isBoardFull() {
		s.Status = StatusFinished
		s.Turn = ""
		return nil
	}

	s.Turn = oppositeRole(role)
	return nil
}

func (s *GameState) Restart() {
	players := s.Players
	*s = NewGameState()
	s.Players = players
	s.Status = StatusPlaying
	s.Turn = s.roleWithSymbol(PlayerSymbolX)
}

func (s *GameState) roleWithSymbol(symbol PlayerSymbol) PlayerRole {
	for role, playerSymbol := range s.Players {
		if playerSymbol == string(symbol) {
			return role
		}
	}
	return PlayerRoleMia
}

func oppositeRole(role PlayerRole) PlayerRole {
	if role == PlayerRoleMia {
		return PlayerRoleMoritz
	}
	return PlayerRoleMia
}

func (s *GameState) hasWinner(symbol string) bool {
	for i := 0; i < 3; i++ {
		if s.Board[i][0] == symbol && s.Board[i][1] == symbol && s.Board[i][2] == symbol {
			return true
		}
		if s.Board[0][i] == symbol && s.Board[1][i] == symbol && s.Board[2][i] == symbol {
			return true
		}
	}

	return (s.Board[0][0] == symbol && s.Board[1][1] == symbol && s.Board[2][2] == symbol) ||
		(s.Board[0][2] == symbol && s.Board[1][1] == symbol && s.Board[2][0] == symbol)
}

func (s *GameState) isBoardFull() bool {
	for row := range s.Board {
		for col := range s.Board[row] {
			if s.Board[row][col] == "" {
				return false
			}
		}
	}
	return true
}
