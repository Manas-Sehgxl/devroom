import type { CSSProperties, ReactNode } from "react";

// A slab is a thick plate with round corners, made from flat HTML parts. Its size
// comes from the CSS variables --w, --h, --t (thickness) and --r (corner radius).

const parts = 5; // strips in each round corner
const light = { x: -0.9, y: 0.25 }; // Seen from above, the light comes from the left.

// shade gives the color of a side that looks in the direction (x, y).
function shade(x: number, y: number) {
  const lit = Math.max(0, x * light.x + y * light.y);
  return `color-mix(in srgb, var(--edge-lit) ${Math.round(lit * 100)}%, var(--edge-dark))`;
}

const turn = (a: number) => [Math.cos(a), Math.sin(a)] as const;

// corner makes the strips of one round corner. (cx, cy) is its center, and "from" the first direction in quarter turns.
function corner(cx: string, cy: string, from: number) {
  return Array.from({ length: parts }, (_, i): CSSProperties => {
    const step = Math.PI / 2 / parts;
    const a = from * (Math.PI / 2) + i * step;
    const [x, y] = turn(a);
    const [mx, my] = turn(a + step / 2);
    const angle = ((a + step / 2) * 180) / Math.PI + 90;
    return {
      width: `calc(var(--r) * ${(2 * Math.sin(step / 2)).toFixed(4)} + 0.6px)`,
      transform: `translate3d(calc(${cx} + var(--r) * ${x.toFixed(4)}), calc(${cy} + var(--r) * ${y.toFixed(4)}), 0) rotateZ(${angle.toFixed(2)}deg) rotateX(-90deg)`,
      background: shade(mx, my),
    };
  });
}

const right = "var(--w) - var(--r)";
const bottom = "var(--h) - var(--r)";
const sides: CSSProperties[] = [
  { width: `calc(${right} - var(--r))`, transform: `translate3d(var(--r), var(--h), 0) rotateX(-90deg)`, background: shade(0, 1) },
  { width: `calc(${bottom} - var(--r))`, transform: `translate3d(0, var(--r), 0) rotateZ(90deg) rotateX(-90deg)`, background: shade(-1, 0) },
  ...corner(right, bottom, 0),
  ...corner("var(--r)", bottom, 1),
  ...corner("var(--r)", "var(--r)", 2),
];

export function Slab({ children }: { children: ReactNode }) {
  return (
    <>
      <div className="edge" aria-hidden="true" />
      <div className="sides" aria-hidden="true">
        {sides.map((s, i) => (
          <i key={i} style={s} />
        ))}
      </div>
      <div className="plate" aria-hidden="true">
        <i />
        <i />
        <i />
        <i />
      </div>
      <div className="face">
        <div className="light" aria-hidden="true" />
        {children}
      </div>
    </>
  );
}
