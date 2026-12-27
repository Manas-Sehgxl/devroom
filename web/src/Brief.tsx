import { X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { act, brief, toast } from "./store";
import type { Target } from "./types";

type Item = { text: string; target?: Target; on: boolean };

const kinds: Record<string, string> = { a: "link", button: "button", img: "picture", input: "field", textarea: "field", select: "list", section: "section", nav: "menu", th: "column" };
const label = (t: Target) => {
  const kind = /^h[1-6]$/.test(t.tag ?? "") ? "heading" : (kinds[t.tag ?? ""] ?? "text");
  return `${kind} "${t.text || t.testId || t.elId || t.tag}"${t.near && t.near !== t.text ? `, below "${t.near}"` : ""}`;
};

// Brief turns notes from a client into comments. The person reads them before the room gets them.
export function Brief({ file, places, close }: { file: File; places: () => Promise<Target[]>; close: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [items, setItems] = useState<Item[] | null>(null);
  const [busy, setBusy] = useState(false);
  const stop = useRef(new AbortController());
  useEffect(() => {
    ref.current?.showModal();
    return () => stop.current.abort();
  }, []);
  const read = async () => {
    setBusy(true);
    try {
      const all = await places();
      const points = await brief(file, all.map(label), stop.current.signal);
      setItems(points.map((x) => ({ text: x.text, target: all[x.place], on: true })));
    } catch (e) {
      if (!stop.current.signal.aborted) toast((e as Error).message, true);
    }
    setBusy(false);
  };
  const change = (i: number, x: Partial<Item>) => setItems(items!.map((o, k) => (k === i ? { ...o, ...x } : o)));
  const ready = items?.filter((i) => i.on && i.text.trim()) ?? [];
  const add = () => {
    ready.forEach((i) => act({ type: "new", text: i.text.trim(), target: i.target }));
    close();
  };
  return (
    <dialog ref={ref} className="look brief" onClose={close} aria-labelledby="brieft">
      <h2 id="brieft">{items ? (items.length ? `${items.length} ${items.length === 1 ? "request" : "requests"} in ${file.name}` : `No requests in ${file.name}`) : file.name}</h2>
      {items ? (
        <ul>
          {!items.length && <li className="none">Sarvam read the file, but found nothing in it that changes this page.</li>}
          {items.map((i, k) => (
            <li key={k} className={i.on ? "" : "off"}>
              <input type="checkbox" aria-label={"Add: " + i.text} checked={i.on} onChange={(e) => change(k, { on: e.target.checked })} />
              <div>
                <textarea aria-label={`Request ${k + 1}`} rows={1} maxLength={1000} value={i.text} onChange={(e) => change(k, { text: e.target.value })} />
                {i.target ? (
                  <span className="chip">
                    <span>{i.target.text || i.target.tag}</span>
                    <button type="button" aria-label={`Remove the element of request ${k + 1}`} onClick={() => change(k, { target: undefined })}>
                      <X size={14} />
                    </button>
                  </span>
                ) : (
                  <small>Not on an element of this page</small>
                )}
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <p className={busy ? "words reading" : "words"} role="status">
          {busy ? "Sarvam is reading the file and looking for its place on your page…" : "Sarvam reads this file and finds the requests in it. You see them before your team does. The file goes to Sarvam, which can keep it for up to 45 days. One page costs about ₹0.50."}
        </p>
      )}
      <footer>
        {items?.length ? (
          <button className="btn main" disabled={!ready.length} onClick={add}>
            Add {ready.length} {ready.length === 1 ? "comment" : "comments"}
          </button>
        ) : (
          !items && (
            <button className="btn main" disabled={busy} onClick={read}>
              {busy ? "Reading…" : "Read the file"}
            </button>
          )
        )}
        <button className="btn quiet end" onClick={close}>
          {items && !items.length ? "Close" : "Cancel"}
        </button>
      </footer>
    </dialog>
  );
}
