import React, { useEffect } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type PlayerRole = "Moritz" | "Mia";
type GameState = "waiting" | "playing" | "finished";
type BoardCell = "" | "X" | "O";
type MessageType = "Choose_Symbol" | "Cell_Click"

// message format from server to client
type GameBoard = {
  board: BoardCell[][];
  currentPlayer: PlayerRole;
  winner: PlayerRole | null;
  state: GameState;
};

type ServerMessage = {
  type?: string;
  board?: GameBoard;
  error?: string;
};

type ClientMessage = {
  type: MessageType;
  role: PlayerRole;
  symbol?:BoardCell;
  row?: number;
  col?:number
}

function App() {
  const [role, setRole] = React.useState<PlayerRole>("Moritz");
  const [status, setStatus] = React.useState("waiting");
  const [cellSymbolForMia, setCellSymbolForMia] = React.useState<BoardCell>("");
  const [message, setMessage] = React.useState<ServerMessage | null>(null);
  const socketRef = React.useRef<WebSocket | null>(null);
  const [cellChosenModal, setCellChosenModal] = React.useState(false);
  const board: BoardCell[][] = message?.board?.board ?? [
    ["", "", ""],
    ["", "", ""],
    ["", "", ""],
  ];

  function connect(playerRole: PlayerRole) {
    setRole(playerRole);
    socketRef.current?.close();

    // connect to the server
    const socket = new WebSocket(`ws://localhost:8080/ws/connect/${playerRole}`);
    socketRef.current = socket;

    // handle connection events, this is called when the connection is established
    socket.onopen = () => {
      if(playerRole === "Mia"){
        setStatus(`Connected, waiting for dad to join`);
        setCellSymbolForMia("");
        setCellChosenModal(true);
      }
      if(playerRole === "Moritz"){
        setStatus(`Connected, waiting for Mia to join`);
      }

    };

    // when a message is received from the server, update the message state
    socket.onmessage = (event) => {
      setMessage(JSON.parse(event.data) as ServerMessage);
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
    console.log(`Cell clicked: ${rowIndex}, ${colIndex}`);
  }

  function disconnect() {
    socketRef.current?.close();
  }

  function handleConfirmSymbol() {
    if (!cellSymbolForMia) return;
    // TODO: send chosen symbol to server
    setCellChosenModal(false);
    
    const dataToSend: ClientMessage = {
      type: "Choose_Symbol",
      role: "Mia",
      symbol: cellSymbolForMia
    }

    socketRef.current?.send(JSON.stringify(dataToSend))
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
            <button type="button" onClick={disconnect}>
              Stop
            </button>
          </aside>

          <section className="board-panel">
          <h1>TicTacToe</h1>
            <p className="status">Connection: {status}</p>
            <p className="role">Current player: {role}</p>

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
