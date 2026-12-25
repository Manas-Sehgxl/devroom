import { useState } from "react";
import type { RoomEntry, State } from "./types";
import { ask, toast } from "./store";
import { Avatar } from "./ui";

const colors = ["#ff9152", "#2fc6b0", "#6cb2ff", "#ffd75e", "#a996ff", "#ff8fb1", "#9bd66b"];
const hash = (s: string) => [...s].reduce((n, c) => (n * 31 + c.charCodeAt(0)) >>> 0, 7);
const plural = (n: number, s: string) => `${n} ${n === 1 ? s : s === "person" ? "people" : s + "s"}`;

function about(r: RoomEntry) {
  if (!r.open) return "Closed";
  const parts = [plural(r.people, "person")];
  if (r.working) parts.push(r.working === 1 ? "1 agent working" : `${r.working} agents working`);
  else if (r.agents) parts.push(plural(r.agents, "agent"));
  return parts.join(", ");
}

export function Rail({ s }: { s: State }) {
  const [adding, setAdding] = useState(false);
  const [dir, setDir] = useState("");
  const [busy, setBusy] = useState("");
  const start = (d: string) => {
    setBusy(d);
    ask("open", "", d);
    toast("Opening the room in a new tab…");
    setTimeout(() => setBusy(""), 5000);
  };
  return (
    <nav className="rail" aria-label="Rooms">
      <h2 className="logo">Devroom</h2>
      <h3>Your rooms</h3>
      <ul>
        {s.rooms.map((r) => {
          const body = (
            <>
              <span className="rn">
                <i style={{ background: colors[hash(r.dir || r.name) % colors.length] }} />
                <b>{r.name}</b>
                {r.open && r.waiting > 0 && <em title={plural(r.waiting, "task") + " to decide"}>{r.waiting}</em>}
              </span>
              <small>{busy === r.dir ? "Opening…" : about(r)}</small>
            </>
          );
          return (
            <li key={(r.dir ?? "") + r.name + (r.url ?? "")}>
              {r.here ? (
                <div className="rm on" aria-current="page">
                  {body}
                </div>
              ) : r.open ? (
                <a className="rm" href={r.url}>
                  {body}
                </a>
              ) : (
                <button className="rm" title={"Open " + r.dir} disabled={busy === r.dir} onClick={() => start(r.dir!)}>
                  {body}
                </button>
              )}
            </li>
          );
        })}
      </ul>
      {adding ? (
        <form
          className="nwf"
          onSubmit={(e) => {
            e.preventDefault();
            if (dir.trim()) start(dir.trim());
            setAdding(false);
            setDir("");
          }}
        >
          <label htmlFor="dir">Project folder</label>
          <input id="dir" autoFocus placeholder="~/code/my-site" value={dir} onChange={(e) => setDir(e.target.value)} onKeyDown={(e) => e.key === "Escape" && setAdding(false)} />
          <div>
            <button className="btn quiet" type="button" onClick={() => setAdding(false)}>
              Cancel
            </button>
            <button className="btn">Open</button>
          </div>
        </form>
      ) : (
        <button className="nw" onClick={() => setAdding(true)}>
          New room
        </button>
      )}
      <div className="self">
        <Avatar name={s.me.name} color={s.me.color} />
        <div>
          <b>{s.me.name}</b>
          <select aria-label="Your language" value={s.me.lang} onChange={(e) => ask("lang", "", e.target.value)}>
            {Object.entries(s.languages).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </div>
      </div>
    </nav>
  );
}
