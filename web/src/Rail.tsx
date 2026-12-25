import { useState } from "react";
import type { RoomEntry, State } from "./types";
import { ask, toast } from "./store";
import { Avatar, useAway } from "./ui";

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
  const tint = new Map<string, string>(); // Each room has its own colour, as long as there are enough.
  for (const r of s.rooms) {
    const k = hash(r.dir || r.name);
    const free = colors.map((_, i) => colors[(k + i) % colors.length]).find((c) => ![...tint.values()].includes(c));
    tint.set(r.dir || r.name, free ?? colors[k % colors.length]);
  }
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
                <i style={{ background: tint.get(r.dir || r.name) }} />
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
      <Self s={s} />
    </nav>
  );
}

function Self({ s }: { s: State }) {
  const [open, setOpen] = useState(false);
  const [name, setName] = useState(s.me.name);
  const ref = useAway<HTMLDivElement>(open, () => setOpen(false));
  return (
    <div className="self" ref={ref}>
      <button className="pp" aria-expanded={open} onClick={() => (setOpen(!open), setName(s.me.name))}>
        <Avatar name={s.me.name} color={s.me.color} />
        <span>
          <b>{s.me.name}</b>
          <small>{s.languages[s.me.lang]}</small>
        </span>
      </button>
      {open && (
        <div className="pop wide up">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (name.trim()) ask("name", "", name.trim()), setOpen(false);
            }}
          >
            <label htmlFor="name">Name</label>
            <input id="name" maxLength={40} value={name} onChange={(e) => setName(e.target.value)} />
            {name.trim() !== s.me.name && <button className="btn">Save</button>}
          </form>
          <label>
            Your language
            <select value={s.me.lang} onChange={(e) => ask("lang", "", e.target.value)}>
              {Object.entries(s.languages).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          {s.sarvam ? (
            <>
              {!!s.models?.length && s.app.project && (
                <label>
                  Model of the Sarvam agent
                  <select value={s.model || s.models[0]} onChange={(e) => ask("model", "", e.target.value)}>
                    {s.models.map((m) => (
                      <option key={m}>{m}</option>
                    ))}
                  </select>
                </label>
              )}
              <label>
                Read finished tasks aloud
                <input type="checkbox" checked={s.speak} onChange={(e) => ask("speak", "", e.target.checked ? "on" : "off")} />
              </label>
              <p>Your key stays on this computer. Comments, tasks and the code that the Sarvam agent reads go to Sarvam.</p>
            </>
          ) : (
            <p>
              Run <code>devroom key</code> and start Devroom again to use Sarvam.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
