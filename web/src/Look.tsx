import { useEffect, useRef, useState } from "react";
import { ask, closeLook, decide as send, slow, useStore } from "./store";
import type { Versions } from "./types";

// Look compares my version of a file with the version of a teammate.
export function Look({ v }: { v: Versions }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [edit, setEdit] = useState(false);
  const [text, setText] = useState(v.draft);
  const { state, hint, busy } = useStore();
  useEffect(() => {
    if (hint?.path === v.path) setText(hint.text), setEdit(true);
  }, [hint, v.path]);
  useEffect(() => ref.current?.showModal(), []);
  const area = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    if (edit && area.current) area.current.scrollTop = Math.max(0, ((v.hunks?.[0]?.line ?? 1) - 4) * 21.6); // Show the conflict first.
  }, [edit, v]);
  const now = state?.code?.items.find((i) => i.path === v.path);
  const still = !!now;
  const newer = !!now && now.seen !== v.seen;
  const [again, setAgain] = useState(false);
  useEffect(() => {
    if (newer && !edit) setAgain(true), ask("look", v.path); // My own text stays until I choose.
  }, [newer, edit, v.path]);
  useEffect(() => {
    if (!still) closeLook();
  }, [still]);
  const decide = (how: string) => send(v.path, how, v.seen, how === "text" ? text : "");
  const ok = v.state === "approve";
  const them = v.from || "The room";
  const hunks = v.hunks ?? [];
  const one = (all: string[]) => (all.length ? all.join("\n") : " ");
  return (
    <dialog ref={ref} className="look" onClose={closeLook} aria-labelledby="lookt">
      <h2 id="lookt">{v.path}</h2>
      {edit && newer ? (
        <p className="again" role="status">
          {them} changed this file again. Your text does not have that change.{" "}
          <button className="btn" onClick={() => setEdit(false)}>
            Show the new version
          </button>
        </p>
      ) : (
        again && !edit && <p className="again" role="status">{them} changed this file again. This is the new version.</p>
      )}
      {edit && hint && <p className="fromsarvam">Sarvam wrote this from both versions. Read it before you use it.</p>}
      {edit ? (
        <textarea ref={area} aria-label="Merged file" spellCheck={false} value={text} onChange={(e) => setText(e.target.value)} />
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
            <button className="btn main" disabled={newer} onClick={() => decide("text")}>
              Use this text
            </button>
            <button className="btn" onClick={() => setEdit(false)}>
              Back
            </button>
          </>
        ) : (
          <>
            <button className="btn main" disabled={newer} onClick={() => decide("theirs")}>
              {ok ? "Allow the change" : `Take ${v.from && v.from !== "the room" ? them + "'s" : "the room's"} version`}
            </button>
            <button className="btn" onClick={() => decide("mine")}>
              {ok ? "Keep my version" : "Keep mine"}
            </button>
            {!ok && v.mine !== null && v.theirs !== null && (
              <>
                {state?.sarvam && (
                  <button className="btn" disabled={busy === "suggest"} onClick={() => slow("suggest", v.path)}>
                    {busy === "suggest" ? "Sarvam is merging…" : "Ask Sarvam to merge"}
                  </button>
                )}
                <button className="btn" onClick={() => (setText(v.draft), setEdit(true))}>
                  Edit by hand
                </button>
              </>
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
