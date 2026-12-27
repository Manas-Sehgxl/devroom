import { AppWindow, ExternalLink, FileCode2, GitCompare, X } from "lucide-react";
import { ask, closeTab, showTab, useStore, type Tab } from "./store";

const base = (p: string) => p.split("/").pop()!;

export function Tabs({ page }: { page: string }) {
  const { tabs, tab, editor } = useStore();
  const now = tabs.find((t) => t.id === tab);
  const close = (t: Tab) => {
    if (t.kind === "file" && t.dirty && !confirm(`Close ${base(t.path)} without saving your changes?`)) return;
    closeTab(t.id);
  };
  return (
    <div className="tabs">
      <div className="tablist" role="tablist" aria-label="Open views">
        <button role="tab" aria-selected={tab === "app"} className="tab" onClick={() => showTab("app")}>
          <AppWindow size={15} />
          App
          <span className="page">{page !== "/" ? page : ""}</span>
        </button>
        {tabs.map((t) => {
          const name = t.kind === "file" ? base(t.path) : t.files.length === 1 ? base(t.files[0].path) + " (change)" : `${t.files.length} files (change)`;
          return (
            <div key={t.id} className={"tab" + (tab === t.id ? " on" : "")} onAuxClick={(e) => e.button === 1 && close(t)}>
              <button role="tab" aria-selected={tab === t.id} title={t.kind === "file" ? t.path : t.files.map((f) => f.path).join(", ")} onClick={() => showTab(t.id)}>
                {t.kind === "file" ? <FileCode2 size={15} /> : <GitCompare size={15} />}
                {name}
              </button>
              <button className={"x" + (t.kind === "file" && t.dirty ? " dirty" : "")} aria-label={`Close ${name}`} title={t.kind === "file" && t.dirty ? "Not saved. Press Ctrl+S to save" : "Close"} onClick={() => close(t)}>
                <X size={14} />
              </button>
            </div>
          );
        })}
      </div>
      {now?.kind === "file" && !now.gone && editor && (
        <button className="ext" onClick={() => ask("editor", now.path)}>
          <ExternalLink size={14} />
          Open in {editor}
        </button>
      )}
    </div>
  );
}
