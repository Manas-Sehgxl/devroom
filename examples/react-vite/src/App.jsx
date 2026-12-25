import { useState } from "react";
import { Album } from "./Album.jsx";
import { albums } from "./albums.js";

export function App() {
  const [mood, setMood] = useState("All");
  const moods = ["All", ...new Set(albums.map((a) => a.mood))];
  const shown = albums.filter((a) => mood === "All" || a.mood === mood);
  return (
    <main>
      <h1>Listening Room</h1>
      <p className="intro">Records for long evenings, chosen by the shop on 12th Main.</p>
      <div className="moods" role="group" aria-label="Mood">
        {moods.map((m) => (
          <button key={m} aria-pressed={m === mood} onClick={() => setMood(m)}>
            {m}
          </button>
        ))}
      </div>
      <div className="grid">
        {shown.map((a) => (
          <Album key={a.title} album={a} />
        ))}
      </div>
    </main>
  );
}
