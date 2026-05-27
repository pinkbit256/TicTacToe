import React from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type PlayerRole = "Moritz" | "Mia";
type GameStatus = "waiting" | "playing" | "finished";
type BoardCell = "" | "X" | "O";
type ClientMessageType = "choose_symbol" | "make_move" | "restart_game";

type GameState = {
  board: BoardCell[][];
  turn: BoardCell;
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
  turn: "",
  winner: "",
  status: "waiting",
  players: {
    Mia: "O",
    Moritz: "X",
  },
};

function App() {
  const [role, setRole] = React.useState<PlayerRole>("Moritz");
  const [status, setStatus] = React.useState("waiting");
  const [cellSymbolForMia, setCellSymbolForMia] = React.useState<BoardCell>("");
  const [gameState, setGameState] = React.useState<GameState>(initialGameState);
  const [error, setError] = React.useState<string | null>(null);
  const socketRef = React.useRef<WebSocket | null>(null);
  const [cellChosenModal, setCellChosenModal] = React.useState(false);
  const board = gameState.board;

  function connect(playerRole: PlayerRole) {
    setRole(playerRole);
    setError(null);
    socketRef.current?.close();

    // connect to the server
    const socket = new WebSocket(`ws://localhost:8080/ws/connect/${playerRole}`);
    socketRef.current = socket;

    // handle connection events, this is called when the connection is established
    socket.onopen = () => {
      if(playerRole === "Mia"){
        setStatus(`waiting for dad to joi....`);
        setCellSymbolForMia("");
      }
      if(playerRole === "Moritz"){
        setStatus(`waiting for Mia to join....`);
      }

    };

    // when a message is received from the server, update the message state
    socket.onmessage = (event) => {
      console.log(event.data)
      const serverMessage = JSON.parse(event.data) as ServerMessage;

      if (serverMessage.type === "state" && serverMessage.state) {
        setGameState(serverMessage.state);
        setStatus(serverMessage.role ? `Connected as ${serverMessage.role}` : serverMessage.state.status);
      }

      if (serverMessage.type === "error") {
        setError(serverMessage.error ?? "Unknown error");
      }
    };

    // when the connection is closed, update the status state
    socket.onclose = () => {
      setStatus("Disconnected");
      socketRef.current = null;
    };

    // when an error occurs, update the status state
    socket.onerror = () => {
      setStatus("Connection error");
    };
  }

  function handleCellClick(rowIndex: number, colIndex: number) {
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

  return (
    <main className="app">
      <section className="game-shell">
        <div className="play-area">
          <aside className="player-panel mia-panel">
            <img src="images/mia.jpg" alt="Mia" className="player-panel-image"/>
            <h2>Mia</h2>
            <button type="button" onClick={() => connect("Mia")}>
              start game
            </button>
            <button type="button" onClick={() => setCellChosenModal(true)}>
              choose a Symbol
            </button>
            <button type="button" onClick={disconnect}>
              Stop
            </button>
          </aside>

          <section className="board-panel">
          <h1>TicTacToe</h1>
            <p className="status">Connection: {status}</p>
            <p className="role">Current player: {role}</p>
            <p className="role">Turn: {gameState.turn || "-"}</p>
            {error && <p className="status">{error}</p>}

            <div className="board" aria-label="TicTacToe board">
              {board.flatMap((row, rowIndex) =>
                row.map((cell, colIndex) => (
                  <button
                    className="cell"
                    type="button"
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
            <img src="images/dad.jpg" alt="Moritz" className="player-panel-image"/>
            <h2>Moritz</h2>
            <p className="role">Symbol: {gameState.players.Moritz || "-"}</p>
            <button type="button" onClick={() => connect("Moritz")}>
            start game
            </button>
            <button type="button" onClick={disconnect}>
              Stop
            </button>
          </aside>
        </div>
      </section>
     {cellChosenModal &&  <div className="modal">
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
            <button type="button" onClick={handleConfirmSymbol}>confirm</button>
            <button type="button" onClick={handleCancelSymbol}>cancel</button>
          </div>
        </div> 
      </div>}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
