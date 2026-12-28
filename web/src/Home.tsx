import { CornerLeftUp, Folder } from "lucide-react";
import { useEffect, useState } from "react";
import { plural } from "./Rail";
import { ask, slowly, useStore } from "./store";
import type { HomeState } from "./types";

// Home is the start screen, for a person who did not start in a project folder.
export function Home({ h, off }: { h: HomeState; off: boolean }) {
  const { busy } = useStore();
  const [invite, setInvite] = useState("");
  const [password, setPassword] = useState("");
  const [key, setKey] = useState("");
  const [here, setHere] = useState(""); // the folder for the room that I join
  const [choose, setChoose] = useState(false);
  const open = (dir: string) => slowly("open", "", dir);
  return (
    <main className="home">
      <header>
        <h1>Devroom</h1>
        <p>Point at anything in your web app, say what to change, and an agent does it.</p>
      </header>
      <div>
        <section>
          <h2>Open a project</h2>
          <PickDir start={h.dir} label={(p) => (busy === "open" ? "Opening…" : p ? "Open this project" : "Open")} need busy={busy === "open"} done={open} />
        </section>
        <section>
          <h2>Join a room</h2>
          <form
            className="joinf"
            onSubmit={(e) => {
              e.preventDefault();
              slowly("join", invite, here, password);
            }}
          >
            <label>
              Invite from your teammate
              <input value={invite} onChange={(e) => setInvite(e.target.value)} placeholder="https://…/j/…" spellCheck={false} />
            </label>
            <div className="two">
              <label>
                Password, if the room has one
                <input type="password" autoComplete="off" value={password} onChange={(e) => setPassword(e.target.value)} />
              </label>
              <button className="btn main" disabled={!invite.trim() || busy === "join"}>
                {busy === "join" ? "Joining…" : "Join"}
              </button>
            </div>
            <p className="hint2">
              {here ? (
                <>
                  Your copy of the project: {here}.{" "}
                </>
              ) : (
                <>The project goes in a new folder in {h.dir + h.sep}Devroom. </>
              )}
              <button type="button" className="linkb" onClick={() => (here ? setHere("") : setChoose(!choose))}>
                {here ? "Use a new folder" : "I already have the project"}
              </button>
            </p>
          </form>
          {choose && !here && <PickDir start={h.dir} label={() => "Use this folder"} done={(d) => (setHere(d), setChoose(false))} />}
        </section>
      </div>
      <div className="side">
        <section className="recent">
          <h2>Your rooms</h2>
          {!h.rooms.length && <p>The projects that you open appear here.</p>}
          <ul>
            {h.rooms.slice(0, 8).map((r) => (
              <li key={(r.dir ?? "") + (r.url ?? "")}>
                <button className="rm" title={r.dir} disabled={busy === "open"} onClick={() => (r.url ? (location.href = r.url) : open(r.dir!))}>
                  <span className="rn">
                    <i style={{ background: r.open ? "#2fc6b0" : "#656c76" }} />
                    <b>{r.name}</b>
                  </span>
                  <small>{r.open ? `Open now, ${plural(r.people, "person")}` : r.dir}</small>
                </button>
              </li>
            ))}
          </ul>
        </section>
        <section>
          <h2>Sarvam</h2>
          {h.key ? (
            <p>Your key is on this computer.</p>
          ) : (
            <form
              className="joinf"
              onSubmit={(e) => {
                e.preventDefault();
                slowly("key", "", "", key);
                setKey("");
              }}
            >
              <p>Add a key to get clear tasks and the Sarvam agent. It stays on this computer.</p>
              <div className="two">
                <label>
                  API key
                  <input type="password" autoComplete="off" placeholder="sk_…" value={key} onChange={(e) => setKey(e.target.value)} />
                </label>
                <button className="btn" disabled={!key.trim() || busy === "key"}>
                  {busy === "key" ? "Trying it…" : "Save"}
                </button>
              </div>
              <a className="linkb" href="https://dashboard.sarvam.ai" target="_blank" rel="noreferrer">
                Get a key from Sarvam
              </a>
            </form>
          )}
        </section>
      </div>
      <footer>{off ? "This start screen ended. Start Devroom again." : `Devroom ${h.version}`}</footer>
    </main>
  );
}

// PickDir walks through the folders of this computer. A web page cannot open the normal folder window and get a path.
function PickDir({ start, label, need, busy, done }: { start: string; label: (project: string) => string; need?: boolean; busy?: boolean; done: (dir: string) => void }) {
  const { dirs } = useStore();
  const [typed, setTyped] = useState(start);
  useEffect(() => ask("dirs", "", start), [start]);
  useEffect(() => {
    if (dirs) setTyped(dirs.path);
  }, [dirs]);
  const go = (p: string) => ask("dirs", "", p);
  return (
    <div className="pickdir">
      <form className="where" onSubmit={(e) => (e.preventDefault(), go(typed))}>
        <button type="button" className="btn" aria-label="Go to the folder above" title="Go to the folder above" disabled={!dirs?.path} onClick={() => go(dirs!.parent)}>
          <CornerLeftUp size={16} />
        </button>
        <input aria-label="Folder" spellCheck={false} value={typed} onChange={(e) => setTyped(e.target.value)} />
      </form>
      <ul>
        {dirs?.items.map((d) => (
          <li key={d.path}>
            <button className="node" onClick={() => go(d.path)}>
              <Folder size={16} />
              <span>{d.name}</span>
              {d.project && <small>{d.project}</small>}
            </button>
          </li>
        ))}
        {dirs && !dirs.items.length && <li className="no">No folders in here</li>}
      </ul>
      <footer>
        <span>{need ? (dirs?.project ? `${dirs.project} project` : "Go to a folder that has a web project") : ""}</span>
        <button className="btn main" disabled={busy || !dirs?.path || (need && !dirs.project)} onClick={() => done(dirs!.path)}>
          {label(dirs?.project ?? "")}
        </button>
      </footer>
    </div>
  );
}
