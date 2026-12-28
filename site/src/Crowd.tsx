import { useEffect, useRef, type CSSProperties } from "react";
import { Cursor } from "./Cursor";

// Three rows of people who walk past each other. public/pictures/crowd.webp has 24 of them, 6 in each line.
// The drawings are Open Peeps by Pablo Stanley (CC0).
const rows = [
  [0, 7, 12, 1, 10, 17, 6, 20],
  [4, 21, 2, 11, 13, 9, 23, 14],
  [16, 3, 18, 5, 22, 19, 8, 15],
];

// People in the last row, where a comment covers nobody. The comments are in docs/screenshot.png.
const says: Record<number, { who: string; name: string; text: string }> = {
  7: { who: "meera", name: "Meera", text: "yahan kitna percent hua woh bhi dikhao" },
  10: { who: "karthik", name: "Karthik", text: "yeh button dikhta hi nahi, bright karo" },
  6: { who: "asha", name: "Asha", text: "scroll karte hi sab layers ek saath khul rahi hain, ek ek karke kholo" },
};

export function Crowd({ moves }: { moves: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  // The picture loads when the visitor comes near, and the people walk only while they are on the screen.
  useEffect(() => {
    const el = ref.current!;
    const near = new IntersectionObserver(([e]) => e.isIntersecting && el.classList.add("near"), { rootMargin: "900px" });
    const here = new IntersectionObserver(([e]) => el.classList.toggle("here", e.isIntersecting));
    near.observe(el);
    here.observe(el);
    return () => {
      near.disconnect();
      here.disconnect();
    };
  }, []);
  return (
    <div className="crowd" ref={ref} data-moves={moves} aria-hidden="true">
      {rows.map((row, r) => (
        <div key={r} className="line">
          {row.map((n, i) => {
            const c = says[n];
            return (
              <div key={n} className="walker" style={{ "--i": i, "--col": n % 6, "--row": Math.floor(n / 6) } as CSSProperties}>
                <div className="step">
                  {c && (
                    <div className="says">
                      <Cursor who={c.who} name={c.name} />
                      <span lang="hi-Latn">{c.text}</span>
                    </div>
                  )}
                  <i />
                </div>
              </div>
            );
          })}
        </div>
      ))}
    </div>
  );
}
