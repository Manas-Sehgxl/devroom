// This script runs inside the app that the team builds. It draws the cursors,
// boxes and pins, and tells the Devroom window where the pointer is. It has no
// token and cannot control the room.
import { describe, find, outline } from "./find";
import type { Cursor, FromProbe, Pin, Scene, Target } from "./types";

const me = document.currentScript as HTMLScriptElement | null;
const port = me?.dataset.window;
const home = `http://${location.hostname}:${port}`; // The window uses the same name.

if (window.parent !== window && port) start();

function start() {
  const tell = (m: FromProbe) => {
    window.parent.postMessage({ devroom: 1, ...m }, home);
  };
  const page = () => location.pathname;

  const host = document.createElement("devroom-layer");
  host.style.cssText = "all:initial;position:fixed;inset:0;z-index:2147483647;pointer-events:none";
  const root = host.attachShadow({ mode: "closed" });
  root.innerHTML = `<style>
    :host{all:initial}*{box-sizing:border-box}
    .c,.p,.b{position:absolute;left:0;top:0;will-change:transform;font:600 14px/1.3 Figtree,ui-sans-serif,system-ui,sans-serif}
    .c svg{display:block;filter:drop-shadow(0 2px 3px rgba(0,0,0,.35))}
    .l{position:absolute;left:18px;top:20px;width:max-content;max-width:280px;padding:4px 10px;border-radius:4px 11px 11px 11px;color:#010409;box-shadow:0 4px 14px -4px rgba(0,0,0,.45)}
    .l p{margin:1px 0 3px;font-weight:500;font-size:15px;overflow-wrap:anywhere}
    .s{position:absolute;left:18px;top:50px;width:max-content;max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;padding:3px 10px;border-radius:9px;background:#f0f6fc;color:#0d1117;font-size:13px;box-shadow:0 4px 14px -4px rgba(0,0,0,.45)}
    .b{border:2px solid;border-radius:9px;transition:opacity .2s}
    .b:before{content:"";position:absolute;inset:0;background:currentColor;opacity:.08;border-radius:6px}
    .p{pointer-events:auto;cursor:pointer;width:30px;height:30px;margin:-28px 0 0 -3px;padding:0;display:grid;place-items:center;border:2px solid #fff;border-radius:15px 15px 15px 4px;color:#010409;font-weight:700;box-shadow:0 4px 12px -2px rgba(0,0,0,.45);transition:scale .16s cubic-bezier(.2,.8,.2,1);transform-origin:0 100%}
    .p:hover,.p.on{scale:1.18}.p:focus-visible{outline:3px solid #6cb2ff;outline-offset:2px}
  </style><div id=x></div>`;
  const layer = root.getElementById("x")!;
  const attach = () => host.isConnected || document.documentElement.append(host);
  attach();

  let scene: Scene = { cursors: [], pins: [], picking: false };
  const nodes = new Map<string, HTMLElement>();
  const spots = new Map<string, { x: number; y: number }>();
  const found = new Map<string, { el: Element | null; until: number; key: string }>();

  const locate = (id: string, t: Target): Element | null => {
    if (t.page !== page()) return null;
    const now = performance.now();
    const key = t.selector + "\n" + t.text;
    const old = found.get(id);
    if (old && old.key === key && old.until > now && (!old.el || old.el.isConnected)) return old.el;
    const el = find(t);
    found.set(id, { el, key, until: now + 600 + Math.random() * 300 });
    return el;
  };
  const node = (id: string, make: () => HTMLElement) => {
    let n = nodes.get(id);
    if (!n) nodes.set(id, (n = make())), layer.append(n);
    return n;
  };
  const div = (cls: string) => Object.assign(document.createElement("div"), { className: cls });

  function drawCursor(c: Cursor, used: Set<string>) {
    const el = locate(c.id, c.target);
    if (!el) return;
    const r = el.getBoundingClientRect();
    const to = c.box ? { x: Math.min(r.right - 14, innerWidth - 40), y: r.bottom + 4 } : { x: r.left + r.width * c.target.x, y: r.top + r.height * c.target.y };
    const id = "c" + c.id;
    used.add(id);
    const n = node(id, () => {
      const d = div("c");
      d.innerHTML = `<svg width="24" height="26" viewBox="0 0 24 26"><path d="M2 2l19 9.5-8.4 2.6L9 23z" stroke="#fff" stroke-width="1.6" stroke-linejoin="round"/></svg><div class="l"></div>`;
      return d;
    });
    const look = [c.name, c.color, c.text, c.status].join("\n");
    if (n.dataset.look !== look) {
      n.dataset.look = look;
      n.querySelector("path")!.setAttribute("fill", c.color);
      const l = n.querySelector<HTMLElement>(".l")!;
      l.style.background = c.color;
      l.textContent = c.name;
      if (c.text) l.append(Object.assign(document.createElement("p"), { textContent: c.text }));
      n.querySelector(".s")?.remove();
      if (c.status) n.append(Object.assign(div("s"), { textContent: c.status }));
    }
    const at = spots.get(id) ?? to;
    const far = Math.hypot(to.x - at.x, to.y - at.y);
    const k = far < 0.5 ? 1 : matchMedia("(prefers-reduced-motion: reduce)").matches ? 1 : 0.28;
    const p = { x: at.x + (to.x - at.x) * k, y: at.y + (to.y - at.y) * k };
    spots.set(id, p);
    n.style.transform = `translate(${p.x}px,${p.y}px)`;
    // Keep the label on the screen.
    const l = n.querySelector<HTMLElement>(".l")!;
    const flip = p.x + 18 + l.offsetWidth > innerWidth - 6;
    l.style.left = flip ? `${-l.offsetWidth + 6}px` : "18px";
    const s = n.querySelector<HTMLElement>(".s");
    if (s) (s.style.left = flip ? `${-s.offsetWidth + 6}px` : "18px"), (s.style.top = `${24 + l.offsetHeight}px`);
    if (c.box) box("b" + c.id, el, c.color, used, 6);
  }

  function box(id: string, el: Element, color: string, used: Set<string>, gap = 4) {
    const r = el.getBoundingClientRect();
    if (!r.width && !r.height) return;
    used.add(id);
    const n = node(id, () => div("b"));
    n.style.color = n.style.borderColor = color;
    n.style.transform = `translate(${r.left - gap}px,${r.top - gap}px)`;
    n.style.width = `${r.width + 2 * gap}px`;
    n.style.height = `${r.height + 2 * gap}px`;
  }

  function drawPin(p: Pin, i: number, used: Set<string>, lost: string[]) {
    if (p.target.page !== page()) return;
    const el = locate("pin" + p.id, p.target);
    if (!el) return void lost.push(p.id);
    const r = el.getBoundingClientRect();
    if (!r.width && !r.height) return;
    const id = "p" + p.id;
    used.add(id);
    const n = node(id, () => {
      const b = Object.assign(document.createElement("button"), { className: "p" });
      b.onclick = () => tell({ type: "pin", id: p.id });
      return b;
    });
    n.textContent = p.label;
    n.setAttribute("aria-label", "Open the comment of " + p.label);
    n.style.background = p.color;
    n.className = p.active ? "p on" : "p";
    // Pins on the same element stand next to each other.
    const near = scene.pins.slice(0, i).filter((q) => q.target.selector === p.target.selector).length;
    const x = Math.min(Math.max(r.right - 6 + near * 20, 6), innerWidth - 34);
    n.style.transform = `translate(${x}px,${Math.max(r.top + 8, 32)}px)`;
    if (p.active) box("f" + p.id, el, p.color, used);
  }

  let hover: Element | null = null;
  let lastLost = "";
  function frame() {
    requestAnimationFrame(frame);
    if (!scene.cursors.length && !scene.pins.length && !scene.picking && !nodes.size) return;
    attach();
    const used = new Set<string>();
    const lost: string[] = [];
    scene.cursors.forEach((c) => drawCursor(c, used));
    scene.pins.forEach((p, i) => drawPin(p, i, used, lost));
    if (scene.picking && hover?.isConnected) box("pick", hover, "#ff9152", used);
    for (const [id, n] of nodes) if (!used.has(id)) n.remove(), nodes.delete(id), spots.delete(id);
    const l = lost.join();
    if (l !== lastLost) (lastLost = l), tell({ type: "missing", ids: lost });
  }
  requestAnimationFrame(frame);

  const cache = new WeakMap<Element, { d: Omit<Target, "x" | "y">; until: number }>();
  const target = (el: Element, e: { clientX: number; clientY: number }): Target => {
    const now = performance.now();
    let c = cache.get(el);
    if (!c || c.until < now || c.d.page !== page()) cache.set(el, (c = { d: describe(el, page()), until: now + 2000 }));
    const r = el.getBoundingClientRect();
    const part = (v: number, size: number) => (size ? Math.round(Math.min(1, Math.max(0, v / size)) * 1000) / 1000 : 0);
    return { ...c.d, x: part(e.clientX - r.left, r.width), y: part(e.clientY - r.top, r.height) };
  };
  const under = (e: PointerEvent | MouseEvent) => {
    const t = e.composedPath()[0];
    if (!(t instanceof Element) || t === document.documentElement || t === host) return document.body;
    // A person points at a drawing or at a named part of it, not at one of its lines.
    const svg = t.closest("svg");
    return svg && t !== svg ? (t.closest("svg [id], svg [aria-label]") ?? svg) : t;
  };

  let next: PointerEvent | null = null;
  let timer = 0;
  addEventListener(
    "pointermove",
    (e) => {
      hover = under(e);
      next = e;
      timer ||= window.setTimeout(() => {
        timer = 0;
        if (next) tell({ type: "move", target: target(under(next), next) });
      }, 45);
    },
    { capture: true, passive: true },
  );
  document.documentElement.addEventListener("pointerleave", () => {
    next = hover = null;
    tell({ type: "move", target: null });
  });
  const stop = (e: Event) => {
    if (!scene.picking || e.composedPath().includes(host)) return;
    e.preventDefault();
    e.stopImmediatePropagation();
    if (e.type === "click") {
      tell({ type: "picked", target: target(under(e as MouseEvent), e as MouseEvent) });
      scene.picking = false;
    }
  };
  for (const k of ["click", "pointerdown", "pointerup", "mousedown", "mouseup"]) addEventListener(k, stop, true);

  addEventListener(
    "keydown",
    (e) => {
      const t = e.composedPath()[0] as HTMLElement;
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key === "p") return e.preventDefault(), tell({ type: "key", key: "palette" });
      if (e.ctrlKey || e.metaKey || e.altKey || t?.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t?.tagName ?? "")) return;
      if (e.key === "/" || e.key === "c" || (e.key === "Escape" && scene.picking)) {
        e.preventDefault();
        tell({ type: "key", key: e.key });
      }
    },
    true,
  );

  addEventListener("message", (e) => {
    if (e.source !== window.parent || e.origin !== home || !e.data?.devroom) return;
    const m = e.data as { type: string; scene?: Scene };
    if (m.type === "scene" && m.scene) {
      const before = scene.focus;
      scene = m.scene;
      document.documentElement.style.cursor = scene.picking ? "crosshair" : "";
      const p = scene.focus !== before && scene.pins.find((x) => x.id === scene.focus);
      if (p) locate("pin" + p.id, p.target)?.scrollIntoView({ block: "center", behavior: "smooth" });
    } else if (m.type === "outline") tell({ type: "outline", targets: outline(page()) });
    else if (m.type === "reload") location.reload();
  });

  let last = "";
  const watch = () => {
    if (page() !== last) (last = page()), tell({ type: "page", page: last });
  };
  setInterval(watch, 250);
  tell({ type: "hello", page: page() });
}
