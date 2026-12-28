import { css } from "@codemirror/lang-css";
import { html } from "@codemirror/lang-html";
import { javascript } from "@codemirror/lang-javascript";
import { json } from "@codemirror/lang-json";
import { markdown } from "@codemirror/lang-markdown";
import { python } from "@codemirror/lang-python";
import { HighlightStyle, syntaxHighlighting } from "@codemirror/language";
import { unifiedMergeView } from "@codemirror/merge";
import { EditorState, type Extension } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { tags as t } from "@lezer/highlight";
import { basicSetup } from "codemirror";
import { useEffect, useRef } from "react";
import { ask, openFile, saveFile, setDirty, type ChangeTab, type FileTab } from "./store";
import type { State } from "./types";
import { AgentName } from "./ui";

const lang = (path: string): Extension => {
  const x = path.split(".").pop()!.toLowerCase();
  if (/^(html?|vue|svelte|astro|xml|svg|hbs|ejs|erb|njk|twig|liquid)$/.test(x)) return html();
  if (/^(css|scss|sass|less|pcss|styl)$/.test(x)) return css();
  if (/^[cm]?[jt]sx?$/.test(x)) return javascript({ jsx: true, typescript: x.includes("t") });
  if (/^(jsonc?|webmanifest)$/.test(x)) return json();
  if (/^mdx?$/.test(x)) return markdown();
  return x === "py" ? python() : [];
};

const look: Extension = [
  EditorView.theme(
    {
      "&": { height: "100%", backgroundColor: "transparent", color: "#f0f6fc", fontSize: "13.5px" },
      "&.cm-focused": { outline: "none" },
      ".cm-scroller": { fontFamily: 'ui-monospace, "JetBrains Mono", "Noto Sans Mono", Menlo, Consolas, monospace', lineHeight: "1.6" },
      ".cm-gutters": { backgroundColor: "transparent", color: "#6e7681", border: "0" },
      ".cm-activeLine": { backgroundColor: "rgb(255 255 255 / 0.035)" },
      ".cm-activeLineGutter": { backgroundColor: "transparent", color: "#d1d7e0" },
      ".cm-cursor": { borderLeftColor: "#ff9152", borderLeftWidth: "2px" },
      "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection": { backgroundColor: "#264f78" },
      ".cm-selectionMatch": { backgroundColor: "#1f3a57" },
      "&.cm-focused .cm-matchingBracket": { backgroundColor: "#264f78", color: "inherit" },
      ".cm-panels": { backgroundColor: "#151b23", color: "#f0f6fc", borderColor: "#30363d" },
      ".cm-panels input, .cm-panels button": { fontSize: "13px" },
      ".cm-button": { backgroundImage: "none", backgroundColor: "#262c36", border: "0", borderRadius: "5px" },
      ".cm-textfield": { backgroundColor: "#010409", border: "1px solid #3d444d", borderRadius: "5px" },
      ".cm-tooltip": { backgroundColor: "#151b23", border: "1px solid #3d444d", borderRadius: "6px" },
      ".cm-tooltip-autocomplete ul li[aria-selected]": { backgroundColor: "#264f78", color: "#fff" },
      ".cm-foldPlaceholder": { backgroundColor: "#262c36", border: "0", color: "#9ca5b0" },
      ".cm-changedLine": { backgroundColor: "rgb(47 198 176 / 0.13) !important" },
      ".cm-changedText": { background: "rgb(47 198 176 / 0.3) !important" },
      ".cm-deletedChunk": { backgroundColor: "rgb(255 107 94 / 0.13)" },
      ".cm-deletedChunk .cm-deletedText": { background: "rgb(255 107 94 / 0.32)" },
      ".cm-collapsedLines": { background: "#151b23", color: "#9ca5b0", padding: "3px 14px" },
      ".cm-changeGutter": { width: "3px" },
      ".cm-changedLineGutter": { background: "#2fc6b0" },
      ".cm-deletedLineGutter": { background: "#ff6b5e" },
    },
    { dark: true },
  ),
  syntaxHighlighting(
    HighlightStyle.define([
      { tag: [t.keyword, t.modifier, t.operatorKeyword, t.controlKeyword], color: "#b7a6ff" },
      { tag: [t.string, t.special(t.string), t.regexp], color: "#a9dc7c" },
      { tag: [t.number, t.bool, t.null, t.atom, t.unit, t.color], color: "#ffc27d" },
      { tag: [t.tagName, t.standard(t.tagName)], color: "#ff9d66" },
      { tag: [t.attributeName, t.className, t.labelName], color: "#ffe08a" },
      { tag: [t.propertyName, t.definition(t.propertyName)], color: "#6fd8c8" },
      { tag: [t.function(t.variableName), t.function(t.propertyName)], color: "#8cc8ff" },
      { tag: [t.typeName, t.namespace], color: "#8cc8ff" },
      { tag: [t.comment, t.meta], color: "#8b949e", fontStyle: "italic" },
      { tag: [t.heading, t.strong], fontWeight: "700", color: "#fff" },
      { tag: [t.link, t.url], color: "#8cc8ff" },
      { tag: t.emphasis, fontStyle: "italic" },
    ]),
  ),
];

// FileView is an editor for one file. New text from the project goes into it while the person has no own changes.
export function FileView({ tab, shown, mayEdit }: { tab: FileTab; shown: boolean; mayEdit: boolean }) {
  const box = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const base = useRef(""); // the text that the person started from
  const loaded = tab.text !== undefined;
  useEffect(() => {
    if (!loaded) return;
    base.current = tab.text!;
    const v = (view.current = new EditorView({
      parent: box.current!,
      state: EditorState.create({
        doc: tab.text,
        extensions: [
          keymap.of([{ key: "Mod-s", preventDefault: true, run: (v) => (mayEdit && saveFile(tab.path, base.current, v.state.doc.toString()), true) }]),
          basicSetup,
          lang(tab.path),
          look,
          EditorState.readOnly.of(!mayEdit),
          EditorView.contentAttributes.of({ "aria-label": tab.path }),
          EditorView.updateListener.of((u) => u.docChanged && setDirty(tab.id, u.state.doc.toString() !== base.current)),
        ],
      }),
    }));
    return () => v.destroy();
  }, [loaded, tab.id, mayEdit]);
  useEffect(() => {
    const v = view.current;
    if (!v || tab.text === undefined) return;
    const now = v.state.doc.toString();
    if (now === base.current || now === tab.sent) {
      // Replace only the part that is different, so the cursor stays.
      let a = 0, b = 0;
      const [x, y] = [now, tab.text];
      while (a < x.length && a < y.length && x[a] === y[a]) a++;
      while (b < x.length - a && b < y.length - a && x[x.length - 1 - b] === y[y.length - 1 - b]) b++;
      base.current = y;
      if (x !== y) v.dispatch({ changes: { from: a, to: x.length - b, insert: y.slice(a, y.length - b) } });
    } else if (tab.sent !== undefined) base.current = tab.sent; // The person typed more after they saved.
    setDirty(tab.id, v.state.doc.toString() !== base.current);
  }, [tab.text, tab.sent, tab.n]);
  useEffect(() => {
    if (shown) view.current?.requestMeasure(), view.current?.focus();
  }, [shown, loaded]);
  return (
    <div className="codeview" hidden={!shown}>
      {tab.gone && <p className="note">This file is not in the project any more.</p>}
      {!mayEdit && <p className="note">You can read the code. To change it, ask the host to let you edit.</p>}
      <div className="cmbox" ref={box} />
    </div>
  );
}

function Diff({ path, before, after }: { path: string; before: string | null; after: string | null }) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const v = new EditorView({
      parent: box.current!,
      doc: after ?? "",
      extensions: [basicSetup, lang(path), look, EditorState.readOnly.of(true), EditorView.editable.of(false), unifiedMergeView({ original: before ?? "", mergeControls: false, collapseUnchanged: { margin: 3, minSize: 5 } })],
    });
    return () => v.destroy();
  }, [path, before, after]);
  return <div ref={box} />;
}

// ChangeView shows what an agent changed for one task.
export function ChangeView({ tab, shown, s }: { tab: ChangeTab; shown: boolean; s: State }) {
  const t = s.threads?.find((x) => x.id === tab.thread);
  return (
    <div className="codeview" hidden={!shown}>
      <header className="what">
        <div>
          <b>{t?.task?.text ?? "Change"}</b>
          <AgentName name={t?.task?.agent} kind={t?.task?.agentKind} />
        </div>
        {s.undo[tab.thread] ? (
          <button className="btn" onClick={() => ask("undo", tab.thread)}>
            Undo the change
          </button>
        ) : (
          <small>This change was undone</small>
        )}
      </header>
      <div className="diffs">
        {tab.files.map((f) => (
          <section key={f.path}>
            <h3>
              <button onClick={() => openFile(f.path)} disabled={f.after === null} title="Open the file">
                {f.path}
              </button>
              {f.before === null && <small>New file</small>}
              {f.after === null && <small>Deleted</small>}
            </h3>
            {shown && <Diff {...f} />}
          </section>
        ))}
      </div>
    </div>
  );
}
