import { ChevronDown, CornerDownLeft } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Files } from "./Files";
import { act, ask, openChange, slow, useStore } from "./store";
import type { Note, State, Thread } from "./types";
import { AgentName, Avatar, colorOf, useAway } from "./ui";

type Props = { s: State; open: string | null; setOpen: (id: string | null) => void; missing: string[] };

const ago = (at: number) => {
  const m = Math.round((Date.now() - at) / 60000);
  if (m < 1) return "now";
  if (m < 60) return `${m} min`;
  if (m < 1440) return `${Math.round(m / 60)} h`;
  return `${Math.round(m / 1440)} d`;
};

// News tells a person what happened while they were away.
function News({ s }: { s: State }) {
  const { busy } = useStore();
  if (!s.sarvam || (!s.news && !s.summary)) return null;
  return (
    <section>
      <div className="card news">
        {s.summary ? (
          <>
            <p className="by">While you were away</p>
            <p className="words">{s.summary}</p>
          </>
        ) : (
          <p className="words">
            {s.news === 1 ? "1 thing" : `${s.news} things`} happened in this room while you were away.
          </p>
        )}
        <div className="acts">
          {!s.summary && (
            <button className="btn main" disabled={busy === "catchUp"} onClick={() => slow("catchUp")}>
              {busy === "catchUp" ? "Sarvam is reading…" : "What did I miss?"}
            </button>
          )}
          <button className="btn quiet" onClick={() => ask("forgetNews")}>
            {s.summary ? "OK" : "Skip"}
          </button>
        </div>
      </div>
    </section>
  );
}

export function Board({ s, open, setOpen, missing }: Props) {
  const all = [...(s.threads ?? [])].filter((t) => t.task).sort((a, b) => b.at - a.at);
  const live = all.filter((t) => !t.resolved);
  const is = (...k: string[]) => (t: Thread) => k.includes(t.task!.state);
  const working = live.filter(is("working"));
  const reading = live.filter(is("reading"));
  const asks = live.filter((t) => is("waiting", "failed")(t) && t.task!.kind === "task");
  const talk = live.filter((t) => is("dismissed")(t) || (is("waiting")(t) && t.task!.kind !== "task"));
  const done = [...live.filter(is("done")), ...all.filter((t) => t.resolved)].sort((a, b) => b.at - a.at);
  const card = (t: Thread) => <Card key={t.id} {...{ s, t, setOpen, open: open === t.id, lost: missing.includes(t.id) }} />;
  if (!all.length)
    return (
      <aside className="board">
        <News s={s} />
        <Files s={s} />
        <div className="none">
          <h2>No tasks yet</h2>
          <p>
            Press <kbd>C</kbd>, click something in your app, and say what is wrong with it. Hinglish is fine.
          </p>
          <p>{s.sarvam ? "Sarvam turns it into a clear task, and you decide if an agent does it." : "Add a Sarvam key with devroom key to get clear tasks."}</p>
          <p>
            Press <kbd>/</kbd> to say something next to your cursor.
          </p>
        </div>
      </aside>
    );
  return (
    <aside className="board" aria-label="Tasks">
      <News s={s} />
      <Files s={s} />
      <Group title="Working now" color={[...new Set(working.map((t) => colorOf(t.task!.agentKind)))]} items={working} card={card} />
      <Group title={s.me.role === "host" || s.me.role === "edit" ? "Needs your OK" : "Waiting"} color="#a996ff" items={[...reading, ...asks]} card={card} />
      <Group title="Comments" color="#6cb2ff" items={talk} card={card} />
      <Group title="Done" color="#2fc6b0" items={done} card={card} />
    </aside>
  );
}

function Group({ title, color, items, card }: { title: string; color: string | string[]; items: Thread[]; card: (t: Thread) => React.ReactNode }) {
  const [more, setMore] = useState(false);
  if (!items.length) return null;
  const shown = more ? items : items.slice(0, 8);
  return (
    <section>
      <h2>
        {[color].flat().map((c) => (
          <i key={c} style={{ background: c }} />
        ))}
        {title}
        {items.length > 1 && <span>{items.length}</span>}
      </h2>
      {shown.map(card)}
      {items.length > shown.length && (
        <button className="btn quiet" onClick={() => setMore(true)}>
          Show {items.length - shown.length} more
        </button>
      )}
    </section>
  );
}

// Said shows a text in my language. The original is one click away.
function Said({ text, translated }: { text: string; translated?: string }) {
  const [orig, setOrig] = useState(false);
  const has = !!translated && translated !== text;
  return (
    <span className="said">
      {has && !orig ? translated : text}
      {has && (
        <button onClick={(e) => (e.stopPropagation(), setOrig(!orig))}>{orig ? "Show translation" : "Show original"}</button>
      )}
    </span>
  );
}

function Card({ s, t, open, setOpen, lost }: { s: State; t: Thread; open: boolean; setOpen: (id: string | null) => void; lost: boolean }) {
  const k = t.task!;
  const n = t.notes[0];
  const ref = useRef<HTMLDivElement>(null);
  const [editing, setEditing] = useState(false);
  const mayEdit = s.me.role === "host" || s.me.role === "edit";
  const mayWrite = s.me.role !== "view";
  useEffect(() => {
    if (open) ref.current?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [open]);
  const where = t.target ? t.target.text || t.target.tag : "";
  const tone = k.state === "working" ? "work" : k.state === "failed" ? "fail" : k.kind === "task" && (k.state === "waiting" || k.state === "reading") ? "ask" : "";
  const isTask = k.kind === "task" && k.state !== "dismissed";

  if ((k.state === "done" || t.resolved) && !open)
    return (
      <button className="row" onClick={() => setOpen(t.id)}>
        <span>{k.kind === "task" ? k.text : n.text}</span>
        {k.state === "done" ? <AgentName name={k.agent} kind={k.agentKind} /> : <small>Closed</small>}
      </button>
    );
  return (
    <div className={`card ${tone}${open ? " open" : ""}`} ref={ref} style={tone === "work" ? ({ "--agent": colorOf(k.agentKind) } as React.CSSProperties) : undefined}>
      <button className="head" aria-expanded={open} onClick={() => setOpen(open ? null : t.id)}>
        <Avatar small name={n.name} color={n.color} />
        <b>{n.name}</b>
        {where && <small title={t.target!.source || t.target!.selector}>{where}</small>}
      </button>
      <p className="words">
        <Said text={n.text} translated={s.tr[n.id]} />
      </p>
      {lost && t.target?.page && <p className="lost">This element is not on the page now. It was changed or removed.</p>}
      {k.state === "reading" && <p className="reads">{s.sarvam || !s.host ? "Sarvam is reading this" : "Reading"}</p>}
      {isTask && k.state !== "reading" && (
        <>
          {k.sarvam && <p className="by" style={{ color: colorOf("sarvam") }}>
              Sarvam understood
            </p>}
          {editing ? (
            <EditTask t={t} close={() => setEditing(false)} />
          ) : (
            (k.sarvam || k.text !== n.text) && (
              <p className="task">
                <Said text={k.text} translated={s.tr[`task:${t.id}:${k.text}`]} />
              </p>
            )
          )}
        </>
      )}
      {k.state === "working" && (
        <p className="now">
          <i />
          <b>{k.agent}</b> {k.file ? <>is editing {k.file}</> : "is reading the code"}
          {k.owner === s.me.id && (
            <button className="btn quiet" onClick={() => ask("stop", t.id)}>
              Stop
            </button>
          )}
        </p>
      )}
      {k.state === "failed" && (
        <p className="why">
          {k.agent} did not finish. {k.result && k.result[0].toUpperCase() + k.result.slice(1) + (/[.!?]$/.test(k.result) ? "" : ".")}
        </p>
      )}
      {k.state === "done" && k.result && (
        <p className="task res">
          <Said text={k.result} translated={s.tr[`result:${t.id}:${k.result}`]} />
        </p>
      )}
      {open && t.notes.length > 1 && (
        <ol className="notes">
          {t.notes.slice(1).map((x) => (
            <Reply key={x.id} n={x} tr={s.tr[x.id]} />
          ))}
        </ol>
      )}
      {!open && t.notes.length > 1 && (
        <button className="more" onClick={() => setOpen(t.id)}>
          {t.notes.length - 1} {t.notes.length === 2 ? "reply" : "replies"}
        </button>
      )}
      {s.asking[t.id] && <p className="reads">Sarvam is reading the code</p>}
      {!editing && (
        <div className="acts">
          {k.kind === "question" && k.state === "waiting" && mayWrite && s.sarvam && s.app.project && !t.resolved && !s.asking[t.id] && (
            <button className="btn sky" onClick={() => ask("ask", t.id)}>
              Ask Sarvam
            </button>
          )}
          {isTask && (k.state === "waiting" || k.state === "failed") && mayEdit && !t.resolved && <SendTo s={s} t={t} again={k.state === "failed"} />}
          {isTask && k.state === "waiting" && mayEdit && !t.resolved && (
            <button className="btn tint" onClick={() => setEditing(true)}>
              Edit
            </button>
          )}
          {isTask && k.state === "waiting" && mayEdit && !t.resolved && (
            <button className="btn quiet" onClick={() => act({ type: "dismiss", id: t.id })}>
              Dismiss
            </button>
          )}
          {!isTask && k.state !== "reading" && k.state !== "done" && mayEdit && open && !t.resolved && (
            <button className="btn tint" onClick={() => act({ type: "edit", id: t.id, text: k.sarvam && k.text ? k.text : n.text })}>
              Make it a task
            </button>
          )}
          {s.undo[t.id] && k.state !== "working" && (
            <button className="btn sky" onClick={() => openChange(t.id)}>
              See the change
            </button>
          )}
          {s.undo[t.id] && k.state !== "working" && (
            <button className="btn tint" onClick={() => ask("undo", t.id)}>
              Undo the change
            </button>
          )}
          {open && mayWrite && k.state !== "working" && (
            <button className="btn quiet" onClick={() => (act({ type: "resolve", id: t.id, off: !!t.resolved }), setOpen(null))}>
              {t.resolved ? "Open again" : "Close"}
            </button>
          )}
        </div>
      )}
      {open && mayWrite && !t.resolved && <ReplyBox id={t.id} />}
      {open && <small className="when">{ago(t.at) === "now" ? "Just now" : ago(t.at) + " ago"}</small>}
    </div>
  );
}

function Reply({ n, tr }: { n: Note; tr?: string }) {
  return (
    <li>
      <b style={{ color: n.agent ? undefined : n.color }}>{n.name}</b> <Said text={n.text} translated={tr} />
    </li>
  );
}

function ReplyBox({ id }: { id: string }) {
  const [v, setV] = useState("");
  return (
    <form
      className="reply"
      onSubmit={(e) => {
        e.preventDefault();
        if (v.trim()) act({ type: "reply", id, text: v.trim() });
        setV("");
      }}
    >
      <input aria-label="Reply" placeholder="Reply" maxLength={1000} value={v} onChange={(e) => setV(e.target.value)} />
      <button aria-label="Send the reply" disabled={!v.trim()}>
        <CornerDownLeft size={17} />
      </button>
    </form>
  );
}

function EditTask({ t, close }: { t: Thread; close: () => void }) {
  const [v, setV] = useState(t.task!.text);
  return (
    <form
      className="edit"
      onSubmit={(e) => {
        e.preventDefault();
        if (v.trim()) act({ type: "edit", id: t.id, text: v.replace(/\s+/g, " ").trim() });
        close();
      }}
    >
      <textarea autoFocus aria-label="Task" rows={4} maxLength={1000} value={v} onChange={(e) => setV(e.target.value)} onKeyDown={(e) => e.key === "Escape" && close()} />
      <div className="acts">
        <button className="btn send">Save</button>
        <button className="btn quiet" type="button" onClick={close}>
          Cancel
        </button>
      </div>
    </form>
  );
}

function SendTo({ s, t, again }: { s: State; t: Thread; again: boolean }) {
  const [list, setList] = useState(false);
  const [busy, setBusy] = useState(false);
  const ref = useAway<HTMLDivElement>(list, () => setList(false));
  const go = (kind: string) => {
    setList(false);
    setBusy(true);
    ask("send", t.id, kind);
    setTimeout(() => setBusy(false), 1500);
  };
  const a = s.myAgents[0];
  if (!a) return <p className="hint">Run “devroom key” to use the Sarvam agent, or install Claude Code.</p>;
  return (
    <div className="split" ref={ref}>
      <button className="btn send" disabled={busy} onClick={() => go(a.kind)}>
        {again ? "Try again" : `Send to ${a.name.replace(" agent", "")}`}
      </button>
      {s.myAgents.length > 1 && (
        <button className="btn send arrow" aria-label="Choose an agent" aria-expanded={list} onClick={() => setList(!list)}>
          <ChevronDown size={17} />
        </button>
      )}
      {list && (
        <div className="pop" role="menu">
          {s.myAgents.map((x) => (
            <button key={x.kind} role="menuitem" onClick={() => go(x.kind)}>
              <span className="nm">
                <i style={{ background: colorOf(x.kind) }} />
                {x.name}
              </span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
