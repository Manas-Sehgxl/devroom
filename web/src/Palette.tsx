import { useEffect, useMemo, useRef, useState } from "react";
import { openFile, useStore } from "./store";

export type Command = { name: string; keys?: string; run: () => void };

// score is higher for a better match, or 0 if the letters are not there in order.
function score(q: string, s: string) {
  const [a, b] = [q.toLowerCase().replaceAll(" ", ""), s.toLowerCase()];
  const at = b.indexOf(q.toLowerCase());
  if (at >= 0) return 1000 - s.length + (at === b.lastIndexOf("/") + 1 ? 500 : 0);
  let i = 0;
  for (const c of b) if (c === a[i]) i++;
  return i === a.length ? 100 - Math.min(99, s.length) + 1 : 0;
}

// Palette finds a file or a command by its name.
export function Palette({ commands, close }: { commands: Command[]; close: () => void }) {
  const { tree } = useStore();
  const ref = useRef<HTMLDialogElement>(null);
  const [q, setQ] = useState("");
  const [n, setN] = useState(0);
  useEffect(() => ref.current?.showModal(), []);
  const found = useMemo(() => {
    const all: Command[] = [...commands, ...(tree ?? []).map((f) => ({ name: f, run: () => openFile(f) }))];
    if (!q.trim()) return all.slice(0, 40);
    return all
      .map((c) => [score(q.trim(), c.name), c] as const)
      .filter(([v]) => v)
      .sort((a, b) => b[0] - a[0])
      .slice(0, 40)
      .map(([, c]) => c);
  }, [q, tree, commands]);
  const go = (c?: Command) => c && (close(), c.run());
  return (
    <dialog ref={ref} className="palette" aria-label="Go to a file or command" onClose={close} onClick={(e) => e.target === ref.current && close()}>
      <input
        autoFocus
        role="combobox"
        aria-expanded
        aria-controls="found"
        aria-activedescendant={found[n] ? "found" + n : undefined}
        aria-label="Go to a file or command"
        placeholder="Go to a file or command"
        value={q}
        onChange={(e) => (setQ(e.target.value), setN(0))}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown") e.preventDefault(), setN(Math.min(n + 1, found.length - 1));
          if (e.key === "ArrowUp") e.preventDefault(), setN(Math.max(n - 1, 0));
          if (e.key === "Enter") e.preventDefault(), go(found[n]);
        }}
      />
      <ul id="found" role="listbox">
        {found.map((c, i) => (
          <li key={c.name} id={"found" + i} role="option" aria-selected={i === n} ref={(e) => void (i === n && e?.scrollIntoView({ block: "nearest" }))} onPointerMove={() => setN(i)} onClick={() => go(c)}>
            <span>{c.name}</span>
            {c.keys && <kbd>{c.keys}</kbd>}
          </li>
        ))}
        {!found.length && <li className="nothing">Nothing has this name</li>}
      </ul>
    </dialog>
  );
}
