import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Board } from "./Board";
import { ChangeView, FileView } from "./Code";
import { CodeStatus } from "./CodeStatus";
import { Look } from "./Look";
import { Palette, type Command } from "./Palette";
import { Home } from "./Home";
import { Bar, Rail } from "./Rail";
import { Stage } from "./Stage";
import { Tabs } from "./Tabs";
import { Top } from "./Top";
import { dismiss, showTab, useStore } from "./store";

export function App() {
  const { state, link, look, tabs, tab, home, closed } = useStore();
  const [side, setSide] = useKept("side");
  const [board, setBoard] = useKept("board");
  const [page, setPage] = useState("/");
  const [finding, setFinding] = useState(false);
  const [invite, setInvite] = useState(false);
  const find = useCallback(() => setFinding(true), []);
  const choose = useCallback((id: string | null) => (setOpen(id), id && setBoard(true)), [setBoard]);
  const [open, setOpen] = useState<string | null>(null); // the comment that is open
  const [missing, setMissing] = useState<string[]>([]);
  const title = useRef("");
  const waiting = (state?.threads ?? []).filter((t) => t.task?.state === "waiting" && t.task.kind === "task" && !t.resolved).length;
  useEffect(() => {
    title.current = state ? `${waiting ? `(${waiting}) ` : ""}${state.room || "Devroom"}` : "Devroom";
    document.title = title.current;
  }, [state, waiting]);

  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey || e.shiftKey) return;
      const f = { p: find, b: () => setSide(!side), j: () => setBoard(!board), s: () => {} }[e.key];
      if (f) e.preventDefault(), f();
    };
    addEventListener("keydown", on);
    return () => removeEventListener("keydown", on);
  }, [side, board, find, setSide, setBoard]);
  const host = !!state?.host;
  const commands = useMemo<Command[]>(
    () => [
      { name: "Point at an element", keys: "C", run: () => dispatchEvent(new KeyboardEvent("keydown", { key: "c" })) },
      { name: "Say something at your cursor", keys: "/", run: () => dispatchEvent(new KeyboardEvent("keydown", { key: "/" })) },
      { name: "Show the app", run: () => showTab("app") },
      ...(host ? [{ name: "Invite people", run: () => setInvite(true) }] : []),
      { name: "Show or hide rooms and files", keys: "Ctrl+B", run: () => setSide(!side) },
      { name: "Show or hide tasks", keys: "Ctrl+J", run: () => setBoard(!board) },
    ],
    [host, side, board, setSide, setBoard],
  );

  if (link === "denied")
    return (
      <Full title="Open this window from the terminal">
        The address needs its private part. Copy the full Window address that <code>devroom</code> shows, or run <code>devroom status</code>.
      </Full>
    );
  if (closed) return <Full title="The room is closed">You can close this window. Your files and comments stay on your computer.</Full>;
  if (home)
    return (
      <>
        <Home h={home} off={link !== "on"} />
        <Toasts />
      </>
    );
  if (!state) return <Full title="Devroom">{link === "off" ? "Devroom does not run now. Start it again in your project folder." : "Opening the room…"}</Full>;
  const mayEdit = state.me.role === "host" || state.me.role === "edit";
  if (state.ended)
    return (
      <Full title={state.ended.includes("password") ? "This room has a password" : "You are not in the room"}>
        {state.ended.includes("password") ? (
          <>
            {upper(state.ended)}. Join again with <code>devroom join -password - '…'</code> and type the password.
          </>
        ) : (
          upper(state.ended)
        )}
      </Full>
    );
  return (
    <div className={`room${side ? "" : " noside"}${board ? "" : " noboard"}`}>
      <Top s={state} invite={invite} setInvite={setInvite} />
      <Bar s={state} {...{ side, board, setSide, setBoard, find }} />
      {side && <Rail s={state} />}
      <div className="middle">
        <Tabs page={page} />
        <Stage s={state} shown={tab === "app"} setPage={setPage} palette={find} open={open} setOpen={choose} setMissing={setMissing} />
        {tabs.map((t) => (t.kind === "file" ? <FileView key={t.id} tab={t} shown={tab === t.id} mayEdit={mayEdit} /> : <ChangeView key={t.id} tab={t} shown={tab === t.id} s={state} />))}
      </div>
      {board && <Board s={state} open={open} setOpen={setOpen} missing={missing} />}
      <footer className="status">
        <CodeStatus s={state} />
        {(!state.online || link !== "on") && (
          <span className="off" role="status" title={state.problem}>
            Connecting again…
          </span>
        )}
        {waiting > 0 && (
          <button onClick={() => setBoard(true)}>
            {waiting} {waiting === 1 ? "task needs" : "tasks need"} an OK
          </button>
        )}
        <span className="end">{state.sarvam ? state.model || "sarvam-105b" : "No Sarvam key"}</span>
        <span>{state.languages[state.me.lang]}</span>
      </footer>
      {finding && <Palette commands={commands} close={() => setFinding(false)} />}
      {look && <Look v={look} />}
      <Toasts />
    </div>
  );
}

function Toasts() {
  const { toasts } = useStore();
  return (
    <div className="toasts" role="status">
      {toasts.map((t) => (
        <button key={t.id} className={t.bad ? "toast bad" : "toast"} onClick={() => dismiss(t.id)}>
          {t.text}
        </button>
      ))}
    </div>
  );
}

// useKept keeps a switch for the next visit.
function useKept(name: string) {
  const [on, set] = useState(() => (localStorage.getItem(name) ?? (name === "side" && innerWidth < 900 ? "off" : "on")) === "on");
  return [on, useCallback((v: boolean) => (localStorage.setItem(name, v ? "on" : "off"), set(v)), [name])] as const;
}

export const upper = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

function Full({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <main className="full">
      <h1>{title}</h1>
      <p>{children}</p>
    </main>
  );
}
