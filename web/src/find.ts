// Describes an element so that another browser, or a later version of the page,
// can find the same element again.
import type { Target } from "./types";

const clip = (s: string, n = 80) => s.replace(/[\p{Cc}\u202a-\u202e\u2066-\u2069\s]+/gu, " ").trim().slice(0, n);
const own = (e: Element) => [...e.childNodes].some((n) => n.nodeType === 3 && n.textContent!.trim());
// textOf names an element as a person would. A chart or a section with a label is not the sum of the texts in it.
export const textOf = (e: Element) => {
  const name = clip(e.getAttribute("aria-label") ?? "");
  if (name && !own(e)) return name;
  return clip((e as HTMLElement).innerText ?? e.textContent ?? "") || name || clip(e.getAttribute("alt") ?? e.getAttribute("placeholder") ?? "");
};
const testId = (e: Element) => e.getAttribute("data-testid") ?? e.getAttribute("data-test") ?? "";
// Libraries make IDs such as ":r1:" that change on each load.
const goodId = (e: Element) => (e.id && !/[:«»]|\d{3,}/.test(e.id) && e.id.length < 80 ? e.id : "");

export function selectorOf(el: Element): string {
  const parts: string[] = [];
  let e: Element | null = el;
  while (e && e !== document.documentElement) {
    const id = goodId(e);
    if (id && document.querySelectorAll("#" + CSS.escape(id)).length === 1) {
      parts.unshift("#" + CSS.escape(id));
      break;
    }
    const tag = CSS.escape(e.localName);
    if (e === document.body) {
      parts.unshift("body");
      break;
    }
    const same = e.parentElement ? [...e.parentElement.children].filter((x) => x.localName === e!.localName) : [e];
    parts.unshift(same.length > 1 ? `${tag}:nth-of-type(${same.indexOf(e) + 1})` : tag);
    e = e.parentElement;
  }
  return parts.join(" > ");
}

function headingBefore(el: Element): string {
  for (let e: Element | null = el; e && e !== document.body; e = e.parentElement) {
    for (let s = e.previousElementSibling; s; s = s.previousElementSibling) {
      const h = /^H[1-4]$/.test(s.tagName) ? s : [...s.querySelectorAll("h1,h2,h3,h4")].pop();
      if (h) return textOf(h);
    }
  }
  return "";
}

// The path of a file on one computer can have a user name in it. Share only the part in the project.
export function shortPath(p: string): string {
  p = p.replace(/\\/g, "/").replace(/\?.*$/, "");
  const m = /(?:^|\/)((?:src|app|pages|components|lib|layouts)\/.*)$/.exec(p);
  return m ? m[1] : p.split("/").pop()!;
}

export function sourceOf(el: Element): string {
  const mark = el.closest("[data-devroom-src]")?.getAttribute("data-devroom-src");
  if (mark) return clip(mark, 200);
  // React 18 and older keep the source position in development builds.
  const key = Object.keys(el).find((k) => k.startsWith("__reactFiber$"));
  let f = key ? (el as any)[key] : null;
  for (let i = 0; f && i < 30; i++, f = f.return) {
    const s = f._debugSource;
    if (s?.fileName) return clip(`${shortPath(s.fileName)}:${s.lineNumber}`, 200);
  }
  return "";
}

export function describe(el: Element, page: string): Omit<Target, "x" | "y"> {
  return {
    page,
    selector: selectorOf(el).slice(0, 600),
    tag: el.localName.slice(0, 40),
    elId: goodId(el),
    testId: clip(testId(el)),
    text: textOf(el),
    near: headingBefore(el),
    source: sourceOf(el),
  };
}

function score(e: Element, t: Target): number {
  let n = 0;
  if (t.elId && e.id === t.elId) n += 6;
  if (t.testId && testId(e) === t.testId) n += 6;
  const s = textOf(e);
  if (t.text && s === t.text) n += 4;
  else if (t.text && s && (s.includes(t.text) || t.text.includes(s)) && Math.min(s.length, t.text.length) > 3) n += 2;
  if (t.source && sourceOf(e) === t.source) n += 3;
  if (t.near && headingBefore(e) === t.near) n += 1;
  return n;
}

const safeQuery = (s: string) => {
  try {
    return document.querySelector(s);
  } catch {
    return null;
  }
};

// find returns null if no element is similar enough. A missing pin is better than a wrong one.
export function find(t: Target): Element | null {
  const at = t.selector ? safeQuery(t.selector) : null;
  if (!t.tag) return at;
  if (at && at.localName === t.tag) {
    // An element without text, such as an image, has only its place.
    if (score(at, t) >= 4 || (!t.text && !t.elId && !t.testId)) return at;
  }
  let best: Element | null = null;
  let most = 3;
  let tie = false;
  const all = document.getElementsByTagName(t.tag);
  for (let i = 0; i < Math.min(all.length, 2000); i++) {
    const n = score(all[i], t) + (all[i] === at ? 1 : 0);
    if (n > most) [best, most, tie] = [all[i], n, false];
    else if (n === most) tie = true;
  }
  if (best && !tie) return best;
  // The text changed, for example because an agent did the task. The place is the best clue then.
  return at && at.localName === t.tag && (!t.near || headingBefore(at) === t.near) ? at : null;
}

// outline lists what a person can see on the page, so that a request in a document can be put on its element.
export function outline(page: string): Target[] {
  const out: Target[] = [];
  const had = new Set<string>();
  for (const e of document.body.querySelectorAll<HTMLElement>("*")) {
    if (out.length >= 200) break;
    if (e.localName === "devroom-layer" || e.closest("script,style,noscript,template") || (e.closest("svg") && e.localName !== "svg" && !e.hasAttribute("aria-label"))) continue;
    if (!own(e) && !e.matches("img,input,select,textarea,button,a,[aria-label],[data-testid]")) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 4 || r.height < 4 || !e.checkVisibility()) continue;
    const key = e.localName + textOf(e);
    if (had.has(key)) continue;
    had.add(key);
    out.push({ ...describe(e, page), x: 0.5, y: 0.5 });
  }
  return out;
}
