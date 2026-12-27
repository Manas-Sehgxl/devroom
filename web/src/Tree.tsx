import { ChevronRight } from "lucide-react";
import { useMemo, useState } from "react";
import { openFile, useStore } from "./store";
import type { State } from "./types";
import { colorOf } from "./ui";

type Dir = { name: string; path: string; dirs: Dir[]; files: string[] };

function build(all: string[]) {
  const top: Dir = { name: "", path: "", dirs: [], files: [] };
  for (const f of all) {
    let d = top;
    const parts = f.split("/");
    for (const p of parts.slice(0, -1)) {
      let n = d.dirs.find((x) => x.name === p);
      if (!n) d.dirs.push((n = { name: p, path: d.path + p + "/", dirs: [], files: [] }));
      d = n;
    }
    d.files.push(f);
  }
  return top;
}

export function Tree({ s }: { s: State }) {
  const { tree, tab } = useStore();
  const top = useMemo(() => build(tree ?? []), [tree]);
  const [flip, setFlip] = useState<Record<string, boolean>>({});
  const small = (tree?.length ?? 0) <= 60; // A small project shows all its files.
  if (!s.app.project || s.app.empty || !tree) return null;
  // mark tells what happens to a file now.
  const mark = (f: string) => {
    const a = s.agents?.find((x) => x.state !== "idle" && x.file === f);
    if (a) return <i className="live" style={{ background: colorOf(a.kind) }} title={`${a.name} ${a.state === "editing" ? "edits" : "reads"} this file`} />;
    if (s.code?.items.some((x) => x.path === f && x.state !== "held")) return <i style={{ background: "#ffd75e" }} title="This file needs your decision" />;
  };
  const row = (d: Dir, deep: number): React.ReactNode => (
    <>
      {d.dirs.map((x) => {
        const open = flip[x.path] ? !small : small;
        return (
          <li key={x.path}>
            <button className="node" aria-expanded={open} style={{ paddingLeft: 10 + deep * 13 }} onClick={() => setFlip({ ...flip, [x.path]: !flip[x.path] })}>
              <ChevronRight size={14} />
              {x.name}
            </button>
            {open && <ul>{row(x, deep + 1)}</ul>}
          </li>
        );
      })}
      {d.files.map((f) => (
        <li key={f}>
          <button className="node" aria-current={tab === "f:" + f || undefined} style={{ paddingLeft: 28 + deep * 13 }} title={f} onClick={() => openFile(f)}>
            <span>{f.split("/").pop()}</span>
            {mark(f)}
          </button>
        </li>
      ))}
    </>
  );
  return (
    <section className="tree" aria-label="Files">
      <h3>Files</h3>
      <ul>{row(top, 0)}</ul>
      {!tree.length && <p>No source files yet.</p>}
    </section>
  );
}
