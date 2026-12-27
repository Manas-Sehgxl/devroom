import { ArrowUp, FileText, Mic, MousePointerClick, Square, X } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Brief } from "./Brief";
import { act, ask, dictate, listenersReload, showTab, toast, useStore } from "./store";
import type { Cursor, FromProbe, Pin, Scene, State, Target } from "./types";
import { colorOf } from "./ui";

type Mode = "comment" | "chat";

export function Stage({ s, shown, setPage, palette, open, setOpen, setMissing }: { s: State; shown: boolean; setPage: (page: string) => void; palette: () => void; open: string | null; setOpen: (id: string | null) => void; setMissing: (ids: string[]) => void }) {
  const { cursors } = useStore();
  const frame = useRef<HTMLIFrameElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const gone = useRef(0);
  const [live, setLive] = useState(false);
  const [picking, setPicking] = useState(false);
  const [target, setTarget] = useState<Target | null>(null);
  const [mode, setMode] = useState<Mode>("comment");
  const [text, setText] = useState("");
  const [said, setSaid] = useState(""); // cursor chat that stays for a moment
  const [doc, setDoc] = useState<File | null>(null);
  const file = useRef<HTMLInputElement>(null);
  const outline = useRef<((t: Target[]) => void) | null>(null);
  const at = useRef<Target | null>(null);
  const [src, origin] = useMemo(() => {
    const u = new URL(s.app.url);
    u.hostname = location.hostname; // localhost and 127.0.0.1 are different places for a browser.
    return [u.href, u.origin];
  }, [s.app.url]);
  const mayWrite = s.me.role !== "view";

  const post = useCallback((m: object) => frame.current?.contentWindow?.postMessage({ devroom: 1, ...m }, origin), [origin]);

  const scene = useMemo<Scene>(() => {
    const threads = (s.threads ?? []).filter((t) => t.target && !t.resolved);
    const all: Cursor[] = [];
    for (const c of Object.values(cursors)) if (c.target && c.person.id !== s.me.id) all.push({ id: c.person.id, name: c.person.name, color: c.person.color, target: c.target, text: c.text });
    for (const a of s.agents ?? []) {
      const t = a.state !== "idle" && threads.find((x) => x.id === a.thread);
      if (t && t.target) all.push({ id: a.id, name: a.name, color: colorOf(a.kind), target: t.target, box: true, status: a.state === "editing" ? `Editing ${a.file?.split("/").pop()}` : a.file ? `Reading ${a.file.split("/").pop()}` : "Thinking" });
    }
    const pins: Pin[] = threads
      .filter((t) => t.task?.state !== "done" || t.id === open)
      .map((t) => ({ id: t.id, color: t.notes[0].color, label: [...t.notes[0].name][0]?.toUpperCase() ?? "?", target: t.target!, active: t.id === open }));
    return { cursors: all, pins, picking, focus: open ?? undefined };
  }, [s, cursors, picking, open]);

  const latest = useRef(scene);
  latest.current = scene;
  useEffect(() => post({ type: "scene", scene }), [scene, post, live]);

  const point = (t: Target | null, chat?: string) => act({ type: "cursor", target: t ?? undefined, text: chat || undefined });
  const chat = useRef("");
  chat.current = mode === "chat" ? text : said;

  const key = useCallback(
    (k: string) => {
      if (k === "Escape") {
        setPicking(false);
        return;
      }
      if (k === "palette") return palette();
      if (!mayWrite) return;
      showTab("app");
      if (k === "/") setMode("chat");
      else setPicking(true), setMode("comment");
      window.focus();
      setTimeout(() => input.current?.focus(), 0); // The app can be behind a code tab.
    },
    [mayWrite, palette],
  );

  useEffect(() => {
    const on = (e: MessageEvent) => {
      if (e.source !== frame.current?.contentWindow || e.origin !== origin || !e.data?.devroom) return;
      const m = e.data as FromProbe;
      switch (m.type) {
        case "hello":
          setLive(true);
          setPage(String(m.page));
          post({ type: "scene", scene: latest.current });
          break;
        case "page":
          setPage(String(m.page));
          break;
        case "move":
          at.current = m.target;
          point(m.target, chat.current);
          break;
        case "picked":
          setPicking(false);
          setTarget(m.target);
          setMode("comment");
          window.focus();
          setTimeout(() => input.current?.focus(), 0);
          break;
        case "pin":
          setOpen(m.id);
          break;
        case "missing":
          clearTimeout(gone.current);
          if (!m.ids.length) setMissing([]);
          else gone.current = setTimeout(() => setMissing(m.ids), 1500); // While the page loads, all elements are missing.
          break;
        case "outline":
          outline.current?.(Array.isArray(m.targets) ? m.targets : []);
          break;
        case "key":
          key(m.key);
      }
    };
    addEventListener("message", on);
    return () => removeEventListener("message", on);
  }, [origin, post, setPage, setOpen, setMissing, key]);

  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement;
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      if (e.key === "Escape") key("Escape");
      else if (!t.isContentEditable && !/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName) && (e.key === "/" || e.key === "c")) e.preventDefault(), key(e.key);
    };
    const again = () => post({ type: "reload" });
    addEventListener("keydown", on);
    listenersReload.add(again);
    return () => {
      removeEventListener("keydown", on);
      listenersReload.delete(again);
    };
  }, [key, post]);

  // Cursor chat goes out while the person types.
  useEffect(() => {
    if (mode === "chat") point(at.current, text);
  }, [text, mode]);
  useEffect(() => {
    if (!said) return;
    const t = setTimeout(() => (setSaid(""), point(at.current)), 5000);
    return () => clearTimeout(t);
  }, [said]);

  const send = (e: React.FormEvent) => {
    e.preventDefault();
    const v = text.trim();
    if (!v) return;
    if (!s.online) return toast("You are not connected to the room now. Your text is still here.", true);
    if (mode === "chat") setSaid(v), setMode("comment");
    else act({ type: "new", text: v, target: target ?? undefined }), setTarget(null);
    setText("");
  };
  // places asks the app what is on the page now. Without an app, the comments have no element.
  const places = () =>
    new Promise<Target[]>((ok) => {
      if (!live) return ok([]);
      const t = setTimeout(() => ok([]), 1500);
      outline.current = (all) => (clearTimeout(t), ok(all));
      post({ type: "outline" });
    });
  const leaveChat = () => (setMode("comment"), setText(""), point(at.current));

  return (
    <main className="stage" hidden={!shown}>
      {s.app.ready ? (
        <iframe ref={frame} src={src} title="The app that your team builds" onLoad={() => post({ type: "scene", scene: latest.current })} allow="clipboard-write" />
      ) : (
        <Waiting s={s} />
      )}
      {mayWrite && (
        <form className={"say " + mode} onSubmit={send}>
          {mode === "chat" ? (
            <span className="chip">
              At your cursor
              <button type="button" aria-label="Stop the cursor chat" onClick={leaveChat}>
                <X size={15} />
              </button>
            </span>
          ) : target ? (
            <span className="chip" title={target.source || target.selector}>
              <span>{target.text || target.tag}</span>
              <button type="button" aria-label="Remove the element" onClick={() => setTarget(null)}>
                <X size={15} />
              </button>
            </span>
          ) : (
            <button type="button" aria-label={picking ? "Click an element" : "Point"} className={picking ? "pick on" : "pick"} aria-pressed={picking} disabled={!live} title="Point at an element (C)" onClick={() => setPicking(!picking)}>
              <MousePointerClick size={19} />
              {picking ? "Click an element" : "Point"}
            </button>
          )}
          <input
            ref={input}
            aria-label={mode === "chat" ? "Cursor chat" : "Comment"}
            maxLength={1000}
            value={text}
            placeholder={mode === "chat" ? "Say something next to your cursor" : target ? "What should change here?" : "What should change?"}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== "Escape") return;
              if (mode === "chat") leaveChat();
              else setTarget(null), setPicking(false);
            }}
          />
          {s.sarvam && mode === "comment" && (
            <button type="button" className="mic" aria-label="Add notes or a document" title="Add notes or a document" onClick={() => file.current?.click()}>
              <FileText size={18} />
            </button>
          )}
          {s.sarvam && mode === "comment" && <Voice near={target?.text ?? ""} done={(v) => (setText((t) => (t ? t + " " : "") + v), input.current?.focus())} />}
          <button className="go" aria-label="Send" disabled={!text.trim()}>
            <ArrowUp size={19} />
          </button>
        </form>
      )}
      <input
        ref={file}
        type="file"
        hidden
        aria-label="Document"
        accept=".pdf,.png,.jpg,.jpeg,.docx"
        onChange={(e) => {
          setDoc(e.target.files?.[0] ?? null);
          e.target.value = "";
        }}
      />
      {doc && <Brief file={doc} places={places} close={() => setDoc(null)} />}
    </main>
  );
}

// Voice records a comment. Sarvam Dictate writes it. The person can change the text before it is sent.
function Voice({ near, done }: { near: string; done: (text: string) => void }) {
  const [state, setState] = useState<"" | "on" | "busy">("");
  const rec = useRef<MediaRecorder | null>(null);
  const click = async () => {
    if (state === "on") return rec.current?.stop();
    try {
      const mic = await navigator.mediaDevices.getUserMedia({ audio: true });
      const r = (rec.current = new MediaRecorder(mic));
      const parts: Blob[] = [];
      const limit = setTimeout(() => r.state === "recording" && r.stop(), 28000); // Dictate takes 30 seconds.
      r.ondataavailable = (e) => parts.push(e.data);
      r.onstop = async () => {
        clearTimeout(limit);
        mic.getTracks().forEach((t) => t.stop());
        setState("busy");
        try {
          done(await dictate(new Blob(parts, { type: r.mimeType }), near));
        } catch (e) {
          toast((e as Error).message, true);
        }
        setState("");
      };
      r.start();
      setState("on");
    } catch {
      toast("The browser did not give access to the microphone.", true);
    }
  };
  useEffect(
    () => () => {
      if (rec.current?.state === "recording") rec.current.stop();
    },
    [],
  );
  return (
    <button type="button" className={"mic " + state} aria-label={state === "on" ? "Stop the recording" : "Speak"} title="Speak" disabled={state === "busy"} onClick={click}>
      {state === "on" ? <Square size={16} fill="currentColor" /> : <Mic size={19} />}
    </button>
  );
}

function Waiting({ s }: { s: State }) {
  const n = s.code?.items.length ?? 0;
  const [busy, setBusy] = useState(false);
  if (s.app.empty)
    return (
      <div className="empty">
        <h2>Get the project from the room</h2>
        {s.code?.on ? (
          <>
            <p>
              This folder is empty: <code>{s.app.dir}</code>. The room has {n === 1 ? "1 file" : `${n} files`} for you. Secrets and packages do not come with them.
            </p>
            <button className="btn main" disabled={!n || busy} onClick={() => (setBusy(true), ask("decideAll", "", "theirs"))}>
              {busy ? "Getting the files…" : "Get the files"}
            </button>
          </>
        ) : (
          <p>You can comment now. To get the code, ask the host to let you edit.</p>
        )}
      </div>
    );
  return (
    <div className="empty">
      {s.app.project ? (
        <>
          <h2>Start your dev server</h2>
          <p>
            Run <code>{s.app.script || "your dev command"}</code> in <code>{s.app.dir}</code>. If the project is new here, install its packages first. Devroom finds the server and shows your app here.
          </p>
        </>
      ) : (
        <>
          <h2>This folder does not have the project</h2>
          <p>To see the app here, get a copy of the project, go to its folder, and join the room again from there. You can still read and write comments now.</p>
        </>
      )}
    </div>
  );
}
