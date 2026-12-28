import { useEffect, useRef, useState, type CSSProperties } from "react";
import { repo } from "./App";
import { Cursor } from "./Cursor";
import { Theme } from "./Theme";

// Each part of the page, and the person whose cursor points at its link.
const parts = [
  { name: "Demo", href: "#top", part: ".track", who: "meera", person: "Meera" },
  { name: "Languages", href: "#examples", part: ".words", who: "asha", person: "Asha" },
  { name: "Approval", href: "#control", part: ".control", who: "karthik", person: "Karthik" },
  { name: "Requests", href: "#notes", part: ".notes", who: "meera", person: "Meera" },
  { name: "Privacy", href: "#leaves", part: ".leaves", who: "asha", person: "Asha" },
  { name: "Install", href: "#install", part: ".install", who: "karthik", person: "Karthik" },
];

// The bar is the title bar of a Devroom window. A teammate points at the part that the visitor reads.
export function Bar({ team, setTeam }: { team: boolean; setTeam: (on: boolean) => void }) {
  const ref = useRef<HTMLElement>(null);
  const [at, setAt] = useState(0);
  const [open, setOpen] = useState(false);
  const [x, setX] = useState<number | null>(null);

  // The part that crosses a line a little above the middle of the screen is the current one.
  useEffect(() => {
    // The flight ends in #examples, which is inside the demo but shows the headline of the next part.
    const found = [...parts.map((p) => document.querySelector(p.part)!), document.querySelector("#examples")!, document.querySelector("footer")!];
    const crosses = found.map(() => false);
    const line = new IntersectionObserver(
      (entries) => {
        for (const e of entries) crosses[found.indexOf(e.target)] = e.isIntersecting;
        const last = crosses.slice(0, parts.length).lastIndexOf(true);
        if (crosses[parts.length + 1]) setAt(parts.length - 1);
        else if (last >= 0) setAt(last === 0 && crosses[parts.length] ? 1 : last);
      },
      { rootMargin: "-45% 0px -55% 0px" },
    );
    found.forEach((e) => line.observe(e));
    return () => line.disconnect();
  }, []);

  useEffect(() => {
    const place = () => {
      const link = ref.current!.querySelectorAll<HTMLElement>(".parts a")[at];
      setX(link.offsetLeft + link.offsetWidth * 0.62);
    };
    place();
    document.fonts.ready.then(place);
    addEventListener("resize", place);
    return () => removeEventListener("resize", place);
  }, [at]);

  useEffect(() => {
    if (!open) return;
    const key = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      setOpen(false);
      ref.current!.querySelector<HTMLElement>(".menu")!.focus();
    };
    const away = (e: PointerEvent) => !ref.current!.contains(e.target as Node) && setOpen(false);
    addEventListener("keydown", key);
    addEventListener("pointerdown", away);
    return () => {
      removeEventListener("keydown", key);
      removeEventListener("pointerdown", away);
    };
  }, [open]);

  const { who, person } = parts[at];
  return (
    <header className={`bar ${who}`} ref={ref} data-open={open}>
      <a className="logo" href="#top">
        Devroom
      </a>
      <button className="menu" type="button" aria-expanded={open} aria-controls="menu" onClick={() => setOpen(!open)}>
        {open ? "Close" : "Menu"}
      </button>
      <div className="fold" id="menu">
        <nav className="parts" aria-label="On this page">
          {parts.map((p, i) => (
            <a key={p.name} href={p.href} aria-current={i === at ? "location" : undefined} onClick={() => setOpen(false)}>
              {p.name}
            </a>
          ))}
          <span className="here" aria-hidden="true" data-shown={x !== null} style={{ "--x": `${x ?? 0}px` } as CSSProperties}>
            <Cursor who={who} name={person} />
          </span>
        </nav>
        <div className="tools">
          <a href={repo}>GitHub</a>
          <button className="theme" type="button" aria-pressed={team} aria-label="Moving cursors" title={team ? "Stop the moving cursors" : "Start the moving cursors"} onClick={() => setTeam(!team)}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M5 4l14 7-6 2-2.5 6z" />
              {!team && <path d="M4 20L20 4" />}
            </svg>
          </button>
          <Theme />
        </div>
      </div>
      <a className="take" href={`${repo}/releases/latest`} data-main={at > 0}>
        Download
      </a>
    </header>
  );
}
