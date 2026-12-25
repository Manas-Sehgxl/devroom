import { useEffect, useRef, useState } from "react";
import { ask, closeLook, useStore } from "./store";
import type { Versions } from "./types";

// Look compares my version of a file with the version of a teammate.
export function Look({ v }: { v: Versions }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [edit, setEdit] = useState(false);
  const [text, setText] = useState(v.draft);
  const { state } = useStore();
  useEffect(() => ref.current?.showModal(), []);
  const still = state?.code?.items.some((i) => i.path === v.path);
  useEffect(() => {
    if (!still) closeLook();
  }, [still]);
  const decide = (how: string) => ask("decide", v.path, how, how === "text" ? text : "");
  const ok = v.state === "approve";
  const them = v.from || "The room";
  const hunks = v.hunks ?? [];
  const one = (all: string[]) => (all.length ? all.join("\n") : " ");
  return (
    <dialog ref={ref} className="look" onClose={closeLook} aria-labelledby="lookt">
      <h2 id="lookt">{v.path}</h2>
      {edit ? (
        <textarea aria-label="Merged file" spellCheck={false} value={text} onChange={(e) => setText(e.target.value)} />
      ) : v.theirs === null || v.mine === null ? (
        <div className="hunks">
          <p>{v.theirs === null ? `${them} deleted this file.` : "You do not have this file now."}</p>
          {v.theirs !== null && <pre className="theirs">{v.theirs}</pre>}
        </div>
      ) : (
        <div className="hunks">
          <div className="pair names">
            <b>You</b>
            <b>{them}</b>
          </div>
          {hunks.map((h, i) => (
            <div className="pair" key={i}>
              <small>Line {h.line}</small>
              <pre>{one(h.mine)}</pre>
              <pre className="theirs">{one(h.theirs)}</pre>
            </div>
          ))}
        </div>
      )}
      <footer>
        {edit ? (
          <>
            <button className="btn main" onClick={() => decide("text")}>
              Use this text
            </button>
            <button className="btn" onClick={() => setEdit(false)}>
              Back
            </button>
          </>
        ) : (
          <>
            <button className="btn main" onClick={() => decide("theirs")}>
              {ok ? "Allow the change" : `Take ${v.from && v.from !== "the room" ? them + "'s" : "the room's"} version`}
            </button>
            <button className="btn" onClick={() => decide("mine")}>
              {ok ? "Keep my version" : "Keep mine"}
            </button>
            {!ok && v.mine !== null && v.theirs !== null && (
              <button className="btn" onClick={() => setEdit(true)}>
                Edit by hand
              </button>
            )}
          </>
        )}
        <button className="btn quiet end" onClick={closeLook}>
          Close
        </button>
      </footer>
    </dialog>
  );
}
