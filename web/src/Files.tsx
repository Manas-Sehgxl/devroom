import { useState } from "react";
import { ask, decide } from "./store";
import type { FileItem, State } from "./types";

const base = (p: string) => p.split("/").pop();

// short shows the first line that is different, from the place where it differs.
const short = (a: string[], b: string[]) => {
  const n = Math.max(0, a.findIndex((l, i) => l !== b[i]));
  const [x, y] = [(a[n] ?? "").trim(), (b[n] ?? "").trim()];
  let k = 0;
  while (k < x.length && x[k] === y[k]) k++;
  k = x.lastIndexOf(" ", k);
  k = k > 0 ? x.lastIndexOf(" ", k - 1) : k;
  return (k > 0 ? "…" : "") + x.slice(Math.max(0, k));
};

// Files shows the files that need a decision from this person.
export function Files({ s }: { s: State }) {
  const c = s.code;
  const first = c?.items.filter((i) => i.state === "differs") ?? [];
  if (!c?.on || (!c.items.length && !c.paused) || (s.app.empty && first.length === c.items.length)) return null;
  const rest = c.items.filter((i) => i.state !== "differs");
  return (
    <section>
      <h2>
        <i style={{ background: "#ffd75e" }} />
        Code
      </h2>
      {c.paused && (
        <div className="card file">
          <p className="task">Code sharing is paused</p>
          <p className="words">
            {c.paused}. {c.waiting > 0 && `${c.waiting} of your files are not shared yet.`}
          </p>
          <div className="acts">
            <button className="btn warm" onClick={() => ask("resume", "", "share")}>
              Share my files
            </button>
            <button className="btn tint" onClick={() => ask("resume", "", "room")}>
              Go back to the room's files
            </button>
          </div>
        </div>
      )}
      {first.length > 0 && !s.app.empty && <First items={first} />}
      {rest.map((i) => (
        <File key={i.path} i={i} host={s.host} />
      ))}
    </section>
  );
}

function First({ items }: { items: FileItem[] }) {
  const [sure, setSure] = useState("");
  const n = items.length;
  const mine = items.filter((i) => i.gone !== "mine").length;
  return (
    <div className="card file">
      <p className="task">{n === 1 ? "1 file is different from the room" : `${n} files are different from the room`}</p>
      <p className="words">Your copy did not start from the same code. Nothing changes until you decide.</p>
      <ul className="paths">
        {items.slice(0, 6).map((i) => (
          <li key={i.path}>
            <button onClick={() => ask("look", i.path)}>{i.path}</button>
            {i.gone === "mine" && <small>you do not have it</small>}
          </li>
        ))}
        {n > 6 && <li>and {n - 6} more</li>}
      </ul>
      {sure ? (
        <div className="acts">
          <p className="words">
            {sure === "theirs" ? `This replaces ${mine} of your files. Devroom saves your versions first.` : `This sends your versions to everyone in the room.`}
          </p>
          <button className="btn warm" onClick={() => ask("decideAll", "", sure)}>
            {sure === "theirs" ? "Replace them" : "Send them"}
          </button>
          <button className="btn quiet" onClick={() => setSure("")}>
            Cancel
          </button>
        </div>
      ) : (
        <div className="acts">
          <button className="btn warm" onClick={() => setSure("theirs")}>
            Use the room's files
          </button>
          <button className="btn tint" onClick={() => setSure("mine")}>
            Use mine
          </button>
        </div>
      )}
    </div>
  );
}

function File({ i, host }: { i: FileItem; host: boolean }) {
  const from = i.from || "A teammate";
  if (i.state === "held")
    return (
      <div className="card file">
        <p className="task">The host must allow your change to {base(i.path)}</p>
        <p className="words">This file can run programs or steer an agent, so it does not go to others by itself.</p>
      </div>
    );
  if (i.state === "approve")
    return (
      <div className="card file">
        <p className="task">
          {from} changed {base(i.path)}
        </p>
        <p className="words">This file can run programs or steer your agent. Look at the change before you allow it.</p>
        <div className="acts">
          <button className="btn warm" onClick={() => ask("look", i.path)}>
            See the change
          </button>
          <button className="btn quiet" onClick={() => decide(i.path, "mine", i.seen)}>
            {host ? "Refuse" : "Keep mine"}
          </button>
        </div>
      </div>
    );
  return (
    <div className="card file">
      <p className="task">
        {i.gone === "theirs" ? `${from} deleted ${base(i.path)}, and you changed it` : i.gone === "mine" ? `You deleted ${base(i.path)}, and ${from} changed it` : `You and ${from} changed the same lines of ${base(i.path)}`}
      </p>
      {i.hunks?.[0] && (
        <div className="peek">
          <code>{short(i.hunks[0].mine, i.hunks[0].theirs) || "(no lines)"}</code>
          <code>{short(i.hunks[0].theirs, i.hunks[0].mine) || "(no lines)"}</code>
        </div>
      )}
      <div className="acts">
        {!i.gone && (
          <button className="btn warm" onClick={() => ask("look", i.path)}>
            Compare
          </button>
        )}
        <button className="btn tint" onClick={() => decide(i.path, "mine", i.seen)}>
          Keep mine
        </button>
        <button className="btn tint" onClick={() => decide(i.path, "theirs", i.seen)}>
          {i.gone === "theirs" ? "Delete it" : "Take theirs"}
        </button>
      </div>
    </div>
  );
}
