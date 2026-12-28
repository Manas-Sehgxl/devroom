import { useEffect, useRef } from "react";
import { Cursor } from "./Cursor";

type Person = { who: string; name: string };

const rand = (from: number, to: number) => from + Math.random() * (to - from);
const travel = 900;

// The frame around an element: around the words of a text, or around the full box of a thing with its own background.
function around(e: Element) {
  const css = getComputedStyle(e);
  const box = e.getBoundingClientRect();
  const gap = 6;
  let { left, right, top, bottom } = box;
  if (css.backgroundColor === "rgba(0, 0, 0, 0)") {
    const words = document.createRange();
    words.selectNodeContents(e);
    ({ left, right, top, bottom } = words.getBoundingClientRect());
    // The lines of a headline are close together, and the next one can be another element. The frame must not touch it.
    const size = parseFloat(css.fontSize);
    if (parseFloat(css.lineHeight) < size * 1.1) {
      const low = /[gjpqy,;]/.test(e.textContent ?? ""); // These letters go below the line.
      top = box.top + size * 0.02 + gap;
      bottom = box.bottom + size * (low ? 0.1 : 0) - gap;
    }
  }
  return { left: left - gap, top: top - gap, width: right - left + 2 * gap, height: bottom - top + 2 * gap };
}

// Cursors that go around on the page, as in a Devroom room. Each one goes to a random [data-point] element
// that the visitor can see, and puts a frame in its color around it.
export function Team({ people }: { people: Person[] }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const layer = ref.current!;
    const home = layer.parentElement!;
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const team = [...layer.children].slice(0, innerWidth < 700 ? 2 : 3).map((el, i) => ({
      cursor: el.querySelector<HTMLElement>(".walk")!,
      frame: el.querySelector<HTMLElement>(".frame")!,
      target: null as Element | null,
      shown: false,
      arrives: 0,
      leaves: performance.now() + 700 + i * 900,
    }));

    const seen = (e: Element) => {
      const r = e.getBoundingClientRect();
      return r.width > 0 && r.top > 8 && r.bottom < innerHeight - 8 && getComputedStyle(e).visibility === "visible";
    };
    const tick = () => {
      const now = performance.now();
      for (const p of team) {
        if (p.target && !seen(p.target)) p.leaves = 0; // The visitor scrolled on, so the cursor follows.
        if (p.arrives && now >= p.arrives && p.leaves) {
          p.arrives = 0;
          p.frame.style.opacity = "1";
        }
        if (now < p.leaves) continue;
        const free = [...home.querySelectorAll("[data-point]")].filter((e) => seen(e) && team.every((other) => other.target !== e));
        p.frame.style.opacity = "0";
        p.target = free[Math.floor(Math.random() * free.length)] ?? null;
        if (!p.target) {
          p.cursor.style.opacity = "0";
          p.shown = false;
          p.leaves = now + 300;
          continue;
        }
        const base = layer.getBoundingClientRect();
        const r = around(p.target);
        const x = r.left - base.left;
        const y = r.top - base.top;
        const w = r.width;
        const h = r.height;
        // The cursor stays at the right side, where its name covers no text. Without space there, it goes to the lower right corner.
        const end = innerWidth - base.left - p.cursor.offsetWidth - 8;
        const to = x + w - 8 <= end ? [x + w - 8, y + h - Math.min(h / 2, 30)] : [end, y + h - 8];
        if (!p.shown) {
          p.cursor.style.transition = "none";
          p.cursor.style.transform = `translate(${to[0] + rand(-160, 0)}px, ${to[1] + rand(60, 160)}px)`;
          p.cursor.getBoundingClientRect(); // The browser must use this place before the cursor starts to move.
          p.cursor.style.transition = "";
          p.shown = true;
        }
        p.cursor.style.opacity = "1";
        p.cursor.style.transform = `translate(${to[0]}px, ${to[1]}px)`;
        const { frame } = p;
        setTimeout(() => {
          frame.style.transform = `translate(${x}px, ${y}px)`;
          frame.style.width = w + "px";
          frame.style.height = h + "px";
        }, 200); // The old frame is gone then.
        p.arrives = now + travel * 0.7;
        p.leaves = now + travel + rand(1600, 3600);
      }
    };

    // The cursors move only while their part of the page is on the screen.
    let timer = 0;
    const watch = new IntersectionObserver(([e]) => {
      clearInterval(timer);
      if (e.isIntersecting) timer = window.setInterval(tick, 150);
    });
    watch.observe(home);
    return () => {
      watch.disconnect();
      clearInterval(timer);
    };
  }, []);
  return (
    <div className="team" ref={ref} aria-hidden="true">
      {people.map((p) => (
        <div key={p.name} className={p.who}>
          <span className="frame" />
          <span className="walk">
            <Cursor {...p} />
          </span>
        </div>
      ))}
    </div>
  );
}
