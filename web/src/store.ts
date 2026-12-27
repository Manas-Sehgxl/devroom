import { useSyncExternalStore } from "react";
import type { Dirs, HomeState, Person, Saved, State, Target, Versions } from "./types";

export type Live = { person: Person; target?: Target; text?: string; at: number };
type Toast = { id: number; text: string; bad: boolean };
export type FileTab = { kind: "file"; id: string; path: string; text?: string; sent?: string; gone?: boolean; dirty?: boolean; n: number };
export type ChangeTab = { kind: "change"; id: string; thread: string; files: { path: string; before: string | null; after: string | null }[] };
export type Tab = FileTab | ChangeTab;
type Store = { home: HomeState | null; dirs: Dirs | null; closed: boolean; tabs: Tab[]; tab: string; tree: string[] | null; editor: string; state: State | null; link: "connecting" | "on" | "off" | "denied"; cursors: Record<string, Live>; toasts: Toast[]; look: Versions | null; saved: Saved[] | null; hint: { path: string; text: string } | null; busy: string };

let store: Store = { home: null, dirs: null, closed: false, tabs: [], tab: "app", tree: null, editor: "", state: null, link: "connecting", cursors: {}, toasts: [], look: null, saved: null, hint: null, busy: "" };
const listeners = new Set<() => void>();
export const get = () => store;
const set = (s: Partial<Store>) => {
  store = { ...store, ...s };
  listeners.forEach((f) => f());
};
export const useStore = () => useSyncExternalStore((f) => (listeners.add(f), () => listeners.delete(f)), get);

let n = 0;
export function toast(text: string, bad = false) {
  if (store.toasts.some((t) => t.text === text)) return;
  const id = ++n;
  set({ toasts: [...store.toasts.slice(-2), { id, text, bad }] });
  setTimeout(() => dismiss(id), bad ? 9000 : 4000);
}
export const dismiss = (id: number) => set({ toasts: store.toasts.filter((t) => t.id !== id) });

// The token arrives after the # in the address. Keep it only in this tab.
const fromHash = location.hash.slice(1);
if (/^[0-9a-f]{64}$/.test(fromHash)) {
  sessionStorage.setItem("token", fromHash);
  history.replaceState(null, "", location.pathname);
}
const token = sessionStorage.getItem("token") ?? "";

let ws: WebSocket | null = null;
let wait = 500;
export function connect() {
  ws = new WebSocket(`ws://${location.host}/ws`);
  ws.onopen = () => ws!.send(JSON.stringify({ token }));
  ws.onmessage = (e) => {
    const m = JSON.parse(e.data);
    if (m.type === "state" && m.home) {
      wait = 500;
      set({ home: m, link: "on" });
    } else if (m.type === "go") location.href = m.url;
    else if (m.type === "dirs") set({ dirs: m });
    else if (m.type === "state") {
      wait = 500;
      const here = new Set((m.people ?? []).map((p: Person) => p.id));
      const cursors = Object.fromEntries(Object.entries(store.cursors).filter(([id]) => here.has(id)));
      if (store.link !== "on") refresh();
      set({ state: m, link: "on", cursors, busy: store.busy === "catchUp" && m.summary ? "" : store.busy });
    } else if (m.type === "cursor") {
      set({ cursors: { ...store.cursors, [m.person.id]: { person: m.person, target: m.target ?? undefined, text: m.text || undefined, at: Date.now() } } });
    } else if (m.type === "toast") {
      if (m.for === store.busy) set({ busy: "" });
      if (m.for === "file" && store.tabs.some((t) => t.id === "f:" + m.id && t.kind === "file" && t.text === undefined)) closeTab("f:" + m.id);
      toast(m.text, m.bad);
    } else if (m.type === "suggestion") set({ hint: { path: m.path, text: m.text }, busy: "" });
    else if (m.type === "audio") read(m.data);
    else if (m.type === "versions") set({ look: m.versions, hint: null });
    else if (m.type === "backups") set({ saved: m.items });
    else if (m.type === "tree") set({ tree: m.items, editor: m.editor ?? "" });
    else if (m.type === "disk") clearTimeout(soon), (soon = setTimeout(refresh, 200));
    else if (m.type === "file") put("f:" + m.path, (t) => (m.gone ? { ...t, gone: true, text: (t as FileTab).text ?? "" } : { ...t, gone: false, text: m.text, sent: m.sent, n: (t as FileTab).n + 1 }) as Tab);
    else if (m.type === "changes") show({ kind: "change", id: "c:" + m.id, thread: m.id, files: m.files });
    else if (m.type === "reload") listenersReload.forEach((f) => f());
  };
  ws.onclose = (e) => {
    if (store.closed) return;
    if (e.code === 4001) return set({ link: "denied" });
    set({ link: "off" });
    setTimeout(connect, wait);
    wait = Math.min(wait * 1.6, 5000);
  };
}
// read plays speech. The browser blocks sound until the person uses the page.
function read(data: string) {
  const url = URL.createObjectURL(new Blob([Uint8Array.from(atob(data), (c) => c.charCodeAt(0))], { type: "audio/mpeg" }));
  const a = new Audio(url);
  a.onended = a.onerror = () => URL.revokeObjectURL(url);
  void a.play().catch(() => URL.revokeObjectURL(url));
}
export const listenersReload = new Set<() => void>();

const raw = (m: object) => {
  if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify(m));
};
export const ask = (type: string, id = "", value = "", text = "") => raw({ type, id, value, text });
// seen names the version that the person looked at. The helper refuses the decision if there is a newer one.
export const decide = (path: string, how: string, seen: string, text = "") => raw({ type: "decide", id: path, value: how, text, seen });
// slow is a command that Sarvam answers after some seconds.
export const slow = (type: string, id = "") => (set({ busy: type }), ask(type, id));
export const slowly = (type: string, id: string, value: string, text = "") => (set({ busy: type }), ask(type, id, value, text));
export const quit = () => (set({ closed: true }), ask("quit"));
export const ready = () => set({ busy: "" });
export async function dictate(audio: Blob, near: string) {
  const r = await fetch("/voice?near=" + encodeURIComponent(near), { method: "POST", body: audio, headers: { Authorization: "Bearer " + token } });
  const m = await r.json();
  if (!r.ok) throw new Error(m.error);
  return m.text as string;
}
export type Point = { text: string; place: number };
// brief sends a document to the helper, and gets the requests in it.
export async function brief(file: File, places: string[], stop: AbortSignal) {
  const f = new FormData();
  f.append("file", file);
  f.append("places", JSON.stringify(places));
  const r = await fetch("/brief", { method: "POST", body: f, signal: stop, headers: { Authorization: "Bearer " + token } });
  const m = await r.json();
  if (!r.ok) throw new Error(m.error);
  return m.points as Point[];
}

// Tabs: the app is always there. Files and changes come after it.
let soon = 0;
const put = (id: string, f: (t: Tab) => Tab) => set({ tabs: store.tabs.map((t) => (t.id === id ? f(t) : t)) });
const show = (t: Tab) => set({ tabs: store.tabs.some((x) => x.id === t.id) ? store.tabs.map((x) => (x.id === t.id && t.kind === "change" ? t : x)) : [...store.tabs, t], tab: t.id });
export const showTab = (id: string) => set({ tab: id });
export const openFile = (path: string) => (show({ kind: "file", id: "f:" + path, path, n: 0 }), ask("file", path));
export const openChange = (id: string) => ask("changes", id);
export const saveFile = (path: string, base: string, text: string) => raw({ type: "save", id: path, base, text });
export const setDirty = (id: string, dirty: boolean) => {
  if (store.tabs.some((t) => t.id === id && t.kind === "file" && !!t.dirty !== dirty)) put(id, (t) => ({ ...t, dirty }) as Tab);
};
export function closeTab(id: string) {
  const i = store.tabs.findIndex((t) => t.id === id);
  const tabs = store.tabs.filter((t) => t.id !== id);
  set({ tabs, tab: store.tab === id ? (tabs[Math.min(i, tabs.length - 1)]?.id ?? "app") : store.tab });
}
// refresh reads the file list and the open files again.
function refresh() {
  ask("tree");
  for (const t of store.tabs) if (t.kind === "file") ask("file", t.path);
}
addEventListener("beforeunload", (e) => {
  if (store.tabs.some((t) => t.kind === "file" && t.dirty)) e.preventDefault();
});

export const closeLook = () => set({ look: null });
export const act = (m: { type: string; id?: string; text?: string; role?: string; off?: boolean; target?: Target }) => raw({ type: "do", do: m });
