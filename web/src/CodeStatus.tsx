import { useState } from "react";
import { ask, useStore } from "./store";
import type { State } from "./types";
import { useAway } from "./ui";

const time = (at: number) => new Date(at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });

export function CodeStatus({ s }: { s: State }) {
  const [open, setOpen] = useState(false);
  const [old, setOld] = useState(false);
  const { saved } = useStore();
  const ref = useAway<HTMLDivElement>(open, () => setOpen(false));
  const c = s.code;
  const may = s.me.role === "host" || s.me.role === "edit";
  if (!c || !may) return null;
  const wait = c.items.filter((i) => i.state !== "held").length;
  if (s.app.empty) return null;
  const now = !c.on ? "Code not shared" : c.paused ? "Paused" : wait ? `${wait} ${wait === 1 ? "file needs" : "files need"} you` : "Code in sync";
  const tone = !c.on ? "" : c.paused || wait ? " wait" : " fine";
  return (
    <div className="slot code" ref={ref}>
      <button className={"cs" + tone} aria-expanded={open} onClick={() => (setOpen(!open), setOld(false))}>
        <i />
        {now}
      </button>
      {open && (
        <div className="pop wide">
          {old ? (
            <>
              <p>Devroom saves a file each time before it replaces it. These are your files from before each change.</p>
              <ul className="paths tall">
                {(saved ?? []).map((b) => (
                  <li key={b.id}>
                    <span>
                      {b.path}
                      <small>
                        {time(b.at)}, {b.why}
                      </small>
                    </span>
                    <button className="btn" onClick={() => (ask("restore", b.id), setOpen(false))}>
                      {b.new ? "Delete again" : "Restore"}
                    </button>
                  </li>
                ))}
                {saved?.length === 0 && <li>Nothing is saved yet.</li>}
              </ul>
            </>
          ) : (
            <>
              <p>
                {c.on ? `${c.files} files are the same for everyone who can edit. ` : ""}Secrets, ignored files and packages always stay on your computer.
              </p>
              {!!c.last?.length && (
                <ul className="paths">
                  {c.last.slice(0, 5).map((x) => (
                    <li key={x.path}>
                      <span>{x.path}</span>
                      <small>
                        {x.by}, {time(x.at)}
                      </small>
                    </li>
                  ))}
                </ul>
              )}
              {c.problems?.map((x) => (
                <p key={x} className="hint">
                  {x}
                </p>
              ))}
              <div className="acts">
                <button className="btn" onClick={() => ask("sync", "", c.on ? "off" : "on")}>
                  {c.on ? "Stop sharing my code" : "Share code again"}
                </button>
                <button className="btn" onClick={() => (ask("backups"), setOld(true))}>
                  Earlier versions
                </button>
              </div>
            </>
          )}
        </div>
      )}
    </div>
  );
}
