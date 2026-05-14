import React from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type PlayerRole = "Moritz" | "Mia";
type GameState =  "waiting" | "playing" | "finished";

// message format from server to client
type GameBoard = {
  board: string[3][3];
  currentPlayer: PlayerRole;
  winner: PlayerRole | null;
  state: GameState;
}

type ServerMessage = {
  type?: string;
  board?: GameBoard;
  error?: string;
};

function App() {
  const [role, setRole] = React.useState<PlayerRole>("Moritz");
  const [status, setStatus] = React.useState("waiting");
  const [message, setMessage] = React.useState<ServerMessage | null>(null);
  const socketRef = React.useRef<WebSocket | null>(null);

  function connect() {
    socketRef.current?.close();

    // connect to the server
    const socket = new WebSocket(`ws://localhost:8080/ws/connect/${role}`);
    socketRef.current = socket;

    // handle connection events, this is called when the connection is established
    socket.onopen = () => {
      setStatus("Connected");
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

  function disconnect() {
    socketRef.current?.close();
  }

  return (
    <main className="app">
      <section className="panel">
        <h1>Tiny TicTacToe</h1>

        <label htmlFor="role">Player</label>
        <select
          id="role"
          value={role}
          onChange={(event) => setRole(event.target.value as PlayerRole)}
        >
          <option value="Moritz">Moritz</option>
          <option value="Mia">Mia</option>
        </select>

        <div className="actions">
          <button type="button" onClick={connect}>
            Start Game
          </button>
          <button type="button" onClick={disconnect}>
            Stop Game
          </button>
        </div>

        <p className="status">Connection: {status}</p>
        <pre>{message ? JSON.stringify(message, null, 2) : "No message yet"}</pre>
      </section>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
