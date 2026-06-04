import React from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type PlayerRole = "Moritz" | "Mia";
type GameStatus = "waiting" | "playing" | "finished";
type BoardCell = "" | "X" | "O";
type ClientMessageType = "choose_symbol" | "make_move" | "restart_game";

type GameState = {
  board: BoardCell[][];
  turn: PlayerRole | "";
  winner: BoardCell;
  status: GameStatus;
  players: Record<PlayerRole, BoardCell>;
};

type ServerMessage = {
  type: "state" | "error";
  role?: PlayerRole;
  state?: GameState;
  error?: string;
};

type ClientMessage = {
  type: ClientMessageType;
  symbol?: BoardCell;
  row?: number;
  col?: number;
};

const initialGameState: GameState = {
  board: [
    ["", "", ""],
    ["", "", ""],
    ["", "", ""],
  ],
  turn: "Mia",
  winner: "",
  status: "waiting",
  players: {
    Mia: "O",
    Moritz: "X",
  },
};

function App() {
  const [role, setRole] = React.useState<PlayerRole | null>(null);
  const [status, setStatus] = React.useState("waiting");
  const [cellSymbolForMia, setCellSymbolForMia] = React.useState<BoardCell>("");
  const [gameState, setGameState] = React.useState<GameState>(initialGameState);
  const [error, setError] = React.useState<string | null>(null);
  const socketRef = React.useRef<WebSocket | null>(null);
  const [cellChosenModal, setCellChosenModal] = React.useState(false);
  const [resultModalClosed, setResultModalClosed] = React.useState(false);
  const board = gameState.board;
  const isConnected = role !== null;
  const resultModalOpen = gameState.status === "finished" && !resultModalClosed;

  function connect(playerRole: PlayerRole) {
    setRole(playerRole);
    setError(null);
    socketRef.current?.close();

    const socket = new WebSocket(`ws://localhost:8080/ws/connect/${playerRole}`);
    socketRef.current = socket;

    socket.onopen = () => {
      if (playerRole === "Mia") {
        setStatus("waiting for dad to join....");
        setCellSymbolForMia("");
      }
      if (playerRole === "Moritz") {
        setStatus("waiting for Mia to join....");
      }
    };

    socket.onmessage = (event) => {
      const serverMessage = JSON.parse(event.data) as ServerMessage;

      if (serverMessage.type === "state" && serverMessage.state) {
        setGameState(serverMessage.state);
        setStatus(serverMessage.role ? `Connected as ${serverMessage.role}` : serverMessage.state.status);
        setResultModalClosed(false);
        if (serverMessage.role) {
          setRole(serverMessage.role);
        }
      }

      if (serverMessage.type === "error") {
        setError(serverMessage.error ?? "Unknown error");
      }
    };

    socket.onclose = () => {
      setStatus("Disconnected");
      socketRef.current = null;
      setRole(null);
    };

    socket.onerror = () => {
      setStatus("Connection error");
    };
  }

  function handleCellClick(rowIndex: number, colIndex: number) {
    if (!role || gameState.status !== "playing" || gameState.turn !== role) return;

    const dataToSend: ClientMessage = {
      type: "make_move",
      row: rowIndex,
      col: colIndex,
    };

    socketRef.current?.send(JSON.stringify(dataToSend));
  }

  function disconnect() {
    socketRef.current?.close();
  }

  function restartGame() {
    setResultModalClosed(false);
    const dataToSend: ClientMessage = {
      type: "restart_game",
    };

    socketRef.current?.send(JSON.stringify(dataToSend));
  }

  function handleConfirmSymbol() {
    if (!cellSymbolForMia) return;
    setCellChosenModal(false);

    const dataToSend: ClientMessage = {
      type: "choose_symbol",
      symbol: cellSymbolForMia,
    };

    socketRef.current?.send(JSON.stringify(dataToSend));
  }

  function handleCancelSymbol() {
    setCellSymbolForMia("");
    setCellChosenModal(false);
  }

  function winnerName() {
    if (!gameState.winner) return "";
    if (gameState.players.Mia === gameState.winner) return "Mia";
    if (gameState.players.Moritz === gameState.winner) return "Moritz";
    return "";
  }

  function renderPlayerActions(playerRole: PlayerRole) {
    if (!isConnected) {
      return (
        <button type="button" onClick={() => connect(playerRole)}>
          Start game
        </button>
      );
    }

    if (role !== playerRole) {
      return null;
    }

    return (
      <>
        <button type="button" onClick={restartGame}>
          Restart game
        </button>
        {playerRole === "Mia" && (
          <button type="button" onClick={() => setCellChosenModal(true)}>
            Choose symbol
          </button>
        )}
        <button type="button" onClick={disconnect}>
          Stop
        </button>
      </>
    );
  }

  function statusText() {
    if (gameState.status === "finished" && gameState.winner) {
      return `Winner: ${winnerName() || gameState.winner}`;
    }
    if (gameState.status === "finished") {
      return "Draw";
    }
    if (gameState.status === "playing") {
      return `Turn: ${gameState.turn}`;
    }
    return status;
  }

  return (
    <main className="app">
      <section className="game-shell">
        <div className="play-area">
          <aside className="player-panel mia-panel">
            <img src="images/mia.jpg" alt="Mia" className="player-panel-image" />
            <h2>Mia</h2>
            <p className="role">Symbol: {gameState.players.Mia || "-"}</p>
            {renderPlayerActions("Mia")}
          </aside>

          <section className="board-panel">
            <h1>TicTacToe</h1>
            <p className="status">Connection: {status}</p>
            <p className="role">Current player: {role || "-"}</p>
            <p className="role">{statusText()}</p>
            {error && <p className="status">{error}</p>}

            <div className="board" aria-label="TicTacToe board">
              {board.flatMap((row, rowIndex) =>
                row.map((cell, colIndex) => (
                  <button
                    className="cell"
                    type="button"
                    disabled={!role || gameState.status !== "playing" || gameState.turn !== role || cell !== ""}
                    key={`${rowIndex}-${colIndex}`}
                    onClick={() => handleCellClick(rowIndex, colIndex)}
                  >
                    {cell}
                  </button>
                )),
              )}
            </div>
          </section>

          <aside className="player-panel moritz-panel">
            <img src="images/dad.jpg" alt="Moritz" className="player-panel-image" />
            <h2>Moritz</h2>
            <p className="role">Symbol: {gameState.players.Moritz || "-"}</p>
            {renderPlayerActions("Moritz")}
          </aside>
        </div>
      </section>

      {cellChosenModal && (
        <div className="modal">
          <div className="modal-container">
            <h2>Choose your cell symbol</h2>
            <div className="modal-content">
              <button
                type="button"
                className={cellSymbolForMia === "X" ? "selected" : ""}
                onClick={() => setCellSymbolForMia("X")}
              >
                X
              </button>
              <button
                type="button"
                className={cellSymbolForMia === "O" ? "selected" : ""}
                onClick={() => setCellSymbolForMia("O")}
              >
                O
              </button>
            </div>
            <div className="confirm-button">
              <button type="button" onClick={handleConfirmSymbol}>
                confirm
              </button>
              <button type="button" onClick={handleCancelSymbol}>
                cancel
              </button>
            </div>
          </div>
        </div>
      )}

      {resultModalOpen && (
        <div className="modal">
          <div className="modal-container">
            <h2>{gameState.winner ? `${winnerName() || gameState.winner} wins` : "Draw"}</h2>
            <div className="confirm-button">
              {role && (
                <button type="button" onClick={restartGame}>
                  restart
                </button>
              )}
              <button type="button" onClick={() => setResultModalClosed(true)}>
                close
              </button>
            </div>
          </div>
        </div>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
