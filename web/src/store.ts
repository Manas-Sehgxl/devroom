import { useSyncExternalStore } from "react";
import type { Person, Saved, State, Target, Versions } from "./types";

export type Live = { person: Person; target?: Target; text?: string; at: number };
type Toast = { id: number; text: string; bad: boolean };
type Store = { state: State | null; link: "connecting" | "on" | "off" | "denied"; cursors: Record<string, Live>; toasts: Toast[]; look: Versions | null; saved: Saved[] | null; hint: { path: string; text: string } | null; busy: string };

let store: Store = { state: null, link: "connecting", cursors: {}, toasts: [], look: null, saved: null, hint: null, busy: "" };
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
    if (m.type === "state") {
      wait = 500;
      const here = new Set((m.people ?? []).map((p: Person) => p.id));
      const cursors = Object.fromEntries(Object.entries(store.cursors).filter(([id]) => here.has(id)));
      set({ state: m, link: "on", cursors, busy: store.busy === "catchUp" && m.summary ? "" : store.busy });
    } else if (m.type === "cursor") {
      set({ cursors: { ...store.cursors, [m.person.id]: { person: m.person, target: m.target ?? undefined, text: m.text || undefined, at: Date.now() } } });
    } else if (m.type === "toast") {
      if (m.for === store.busy) set({ busy: "" });
      toast(m.text, m.bad);
    } else if (m.type === "suggestion") set({ hint: { path: m.path, text: m.text }, busy: "" });
    else if (m.type === "audio") read(m.data);
    else if (m.type === "versions") set({ look: m.versions, hint: null });
    else if (m.type === "backups") set({ saved: m.items });
    else if (m.type === "reload") listenersReload.forEach((f) => f());
  };
  ws.onclose = (e) => {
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
export const closeLook = () => set({ look: null });
export const act = (m: { type: string; id?: string; text?: string; role?: string; off?: boolean; target?: Target }) => raw({ type: "do", do: m });
