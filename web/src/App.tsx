import { useEffect, useRef, useState } from "react";
import { Board } from "./Board";
import { Look } from "./Look";
import { Rail } from "./Rail";
import { Stage } from "./Stage";
import { Top } from "./Top";
import { dismiss, useStore } from "./store";

export function App() {
  const { state, link, toasts, look } = useStore();
  const [open, setOpen] = useState<string | null>(null); // the comment that is open
  const [missing, setMissing] = useState<string[]>([]);
  const title = useRef("");
  const waiting = (state?.threads ?? []).filter((t) => t.task?.state === "waiting" && t.task.kind === "task" && !t.resolved).length;
  useEffect(() => {
    title.current = state ? `${waiting ? `(${waiting}) ` : ""}${state.room || "Devroom"}` : "Devroom";
    document.title = title.current;
  }, [state, waiting]);

  if (link === "denied")
    return (
      <Full title="Open this window from the terminal">
        The address needs its private part. Copy the full Window address that <code>devroom</code> shows, or run <code>devroom status</code>.
      </Full>
    );
  if (!state) return <Full title="Devroom">{link === "off" ? "Devroom does not run now. Start it again in your project folder." : "Opening the room…"}</Full>;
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
    <div className="room">
      <Rail s={state} />
      <Top s={state} linked={link === "on"} />
      <Stage s={state} open={open} setOpen={setOpen} setMissing={setMissing} />
      <Board s={state} open={open} setOpen={setOpen} missing={missing} />
      {look && <Look v={look} />}
      <div className="toasts" role="status">
        {toasts.map((t) => (
          <button key={t.id} className={t.bad ? "toast bad" : "toast"} onClick={() => dismiss(t.id)}>
            {t.text}
          </button>
        ))}
      </div>
    </div>
  );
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
