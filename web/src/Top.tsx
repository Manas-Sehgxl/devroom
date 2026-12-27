import { Check, Copy } from "lucide-react";
import { useState } from "react";
import type { Person, Role, State } from "./types";
import { act, ask, toast, useStore } from "./store";
import { CodeStatus } from "./CodeStatus";
import { Avatar, colorOf, useAway } from "./ui";

const can: Record<Role, string> = { view: "Can view", comment: "Can comment", edit: "Can edit", host: "Host" };

function doing(p: Person, s: State, live: ReturnType<typeof useStore>["cursors"]) {
  if (p.id === s.me.id) return p.role === "host" ? "Host, you" : "You";
  const c = live[p.id];
  if (c?.target) {
    const what = c.target.text ?? "";
    return what && what.length <= 40 ? `On “${what}”` : "Looking at the page";
  }
  return can[p.role];
}

export function Top({ s, linked }: { s: State; linked: boolean }) {
  const { cursors } = useStore();
  const [who, setWho] = useState("");
  const [invite, setInvite] = useState(false);
  const ref = useAway<HTMLDivElement>(!!who, () => setWho(""));
  const inv = useAway<HTMLDivElement>(invite, () => setInvite(false));
  const people = s.people ?? [];
  const all = s.agents ?? [];
  const agents = all.filter((a) => a.state !== "idle"); // Idle agents need less space.
  const idle = all.filter((a) => a.state === "idle").sort((a, b) => Number(b.owner === s.me.id) - Number(a.owner === s.me.id));
  const kinds = idle.filter((a, i) => idle.findIndex((b) => b.kind === a.kind) === i); // One picture for each kind.
  return (
    <header className="top">
      <h1>{s.room || "Joining…"}</h1>
      <span className="sep" />
      <div className="who" ref={ref}>
        {people.map((p) => (
          <div key={p.id} className="slot">
            <button className="pp" aria-expanded={who === p.id} disabled={!s.host || p.id === s.me.id} onClick={() => setWho(who === p.id ? "" : p.id)}>
              <Avatar name={p.name} color={p.color} />
              <span>
                <b>{p.name}</b>
                <small>{doing(p, s, cursors)}</small>
              </span>
            </button>
            {who === p.id && (
              <div className="pop" role="menu">
                {(["view", "comment", "edit"] as Role[]).map((r) => (
                  <button
                    key={r}
                    role="menuitemradio"
                    aria-checked={p.role === r}
                    onClick={() => {
                      act({ type: "role", id: p.id, role: r });
                      setWho("");
                    }}
                  >
                    {can[r]}
                    {p.role === r && <Check size={16} />}
                  </button>
                ))}
                <button
                  className="danger"
                  role="menuitem"
                  onClick={() => {
                    act({ type: "kick", id: p.id });
                    setWho("");
                  }}
                >
                  Remove from the room
                </button>
              </div>
            )}
          </div>
        ))}
        {all.length > 0 && <span className="sep" />}
        {agents.map((a) => {
          const file = a.file?.split("/").pop();
          const state = a.state === "editing" ? `Editing ${file || "code"}` : file ? `Reading ${file}` : "Thinking";
          return (
            <div key={a.id} className="pp busy" title={a.file || a.name}>
              <Avatar agent name={a.name} color={colorOf(a.kind)} />
              <span>
                <b>{a.name}</b>
                <small>{state}</small>
              </span>
            </div>
          );
        })}
        {idle.length > 0 && (
          <div className="pp idle">
            <span className="stack">
              {kinds.map((a) => (
                <span key={a.id} title={`${a.name}, with ${idle.filter((b) => b.kind === a.kind).map((b) => people.find((p) => p.id === b.owner)?.name ?? "").join(" and ")}`}>
                  <Avatar agent name={a.name} color={colorOf(a.kind)} />
                </span>
              ))}
            </span>
            <span>
              <b>{idle.length === 1 ? idle[0].name : `${idle.length} agents`}</b>
              <small>Ready</small>
            </span>
          </div>
        )}
      </div>
      {(!s.online || !linked) && (
        <span className="off" role="status" title={s.problem}>
          Connecting again…
        </span>
      )}
      <CodeStatus s={s} />
      {s.host && (
        <div className="slot inv" ref={inv}>
          <button className="btn main" aria-expanded={invite} onClick={() => setInvite(!invite)}>
            Invite
          </button>
          {invite && <Invite s={s} />}
        </div>
      )}
    </header>
  );
}

function Invite({ s }: { s: State }) {
  const [copied, setCopied] = useState(false);
  const [pw, setPw] = useState("");
  const cmd = `devroom join '${s.invite}'`;
  const near = /\/\/(localhost|127\.)/.test(s.invite ?? "");
  const copy = async () => {
    await navigator.clipboard.writeText(cmd);
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  };
  return (
    <div className="pop wide">
      <p>Send this command to a teammate. They run it in their copy of the project.</p>
      <div className="copy">
        <code>{cmd}</code>
        <button className="btn main" onClick={copy}>
          {copied ? <Check size={17} /> : <Copy size={17} />}
          {copied ? "Copied" : "Copy"}
        </button>
      </div>
      {near && (
        <div className="far">
          <p>This link works only on this computer.</p>
          <button className="btn" disabled={s.tunnel === "starting"} onClick={() => ask("tunnel")}>
            {s.tunnel === "starting" ? "Getting a public address…" : "Make a link for other computers"}
          </button>
        </div>
      )}
      {s.tunnel === "on" && <p>This link works from any computer until you close the room. It goes through Cloudflare, which cannot read your room.</p>}
      <label>
        New people
        <select value={s.joinRole} onChange={(e) => ask("joinRole", "", e.target.value)}>
          <option value="view">can view</option>
          <option value="comment">can comment</option>
          <option value="edit">can edit the code</option>
        </select>
      </label>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          ask("password", "", pw);
          toast(pw ? "The room has a password now." : "The room has no password now.");
          setPw("");
        }}
      >
        <label htmlFor="pw">Password</label>
        <input id="pw" type="password" autoComplete="new-password" placeholder={s.password ? "Set. Type a new one" : "None"} value={pw} onChange={(e) => setPw(e.target.value)} />
        <button className="btn">{!pw && s.password ? "Remove" : "Set"}</button>
      </form>
    </div>
  );
}
