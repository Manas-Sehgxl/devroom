import { useState } from "react";
import { Inside } from "./Inside";
import { First } from "./First";
import { Foot } from "./Foot";
import { Theme } from "./Theme";

export const repo = "https://github.com/Manas-Sehgxl/devroom";

export function App() {
  const [team, setTeam] = useState(true);
  return (
    <>
      <header className="bar">
        <a className="logo" href="#top">
          Devroom
        </a>
        <nav aria-label="Main">
          <a href="#install">Install</a>
          <a href={repo}>GitHub</a>
          <button className="theme" type="button" aria-pressed={team} aria-label="Moving cursors and people" title={team ? "Stop the moving cursors and people" : "Start the moving cursors and people"} onClick={() => setTeam(!team)}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M5 4l14 7-6 2-2.5 6z" />
              {!team && <path d="M4 20L20 4" />}
            </svg>
          </button>
          <Theme />
        </nav>
      </header>
      <main id="top">
        <First team={team} />
        <Inside team={team} />
      </main>
      <Foot moves={team} />
    </>
  );
}
