import { useEffect, useRef } from "react";
import { approveAt, at, length, waitFrom, type Moment } from "./timeline";

// The measures of the scene. scene.css has their values for each screen size, and the browser changes them to px and degrees.
const names = [
  ...["u", "w", "h", "t", "gap", "split", "mid", "phone"],
  ...["x-closed", "y-closed", "size-closed", "tilt-closed", "spin-closed"],
  ...["x-open", "y-open", "size-open", "tilt-open", "spin-open"],
  ...["x-focus", "y-focus", "size-focus", "at-x", "at-y"],
] as const;
type Measures = Record<(typeof names)[number], number>;

const mix = (a: number, b: number, part: number) => a + (b - a) * part;
const sin = (deg: number) => Math.sin((deg * Math.PI) / 180);
const cos = (deg: number) => Math.cos((deg * Math.PI) / 180);

// pose gives the place of the window or, when it is open, of its first layer.
function pose(m: Measures, s: Moment, grow: number, width: number) {
  const tilt0 = mix(m["tilt-closed"], m["tilt-open"], s.open);
  const spin0 = mix(m["spin-closed"], m["spin-open"], s.open);
  const size0 = mix(m["size-closed"], m["size-open"], s.open);
  const x0 = mix(m["x-closed"], m["x-open"], s.open);
  const y0 = mix(m["y-closed"], m["y-open"], s.open);

  // The flight. The camera goes to one point on the screen of the window. (dx, dy) goes from the center to that point.
  const dx = m.w * (m["at-x"] - 0.5);
  const dy = m.h * (m["at-y"] - 0.5);
  const seen = (size: number, tilt: number, spin: number) => [size * (dx * cos(spin) - dy * sin(spin)), size * (dx * sin(spin) + dy * cos(spin)) * cos(tilt)];
  const tilt = tilt0 * (1 - s.level);
  const spin = spin0 * (1 - s.level);
  const size = size0 * grow ** s.fly; // Each step makes the window larger by the same factor, like a camera at a constant speed.
  const [px, py] = seen(size0, tilt0, spin0);
  const [qx, qy] = seen(size, tilt, spin);
  const atX = mix(x0 + px, width / 2, s.fly);
  const atY = mix(y0 + py, m.mid, s.fly);
  return {
    atX, // The point that the camera goes to.
    atY,
    x: atX - qx,
    y: atY - qy,
    size,
    tilt,
    spin,
    step: (m.t * sin(tilt) + 2 * m.u) * size + m.gap * s.open, // How far each layer is below the one above it, with a thin seam.
  };
}

// useScene connects the scroll position to the scene. For each frame it writes only transform and opacity.
// It calls approve(true) when the visitor scrolls past the task, and approve(false) when they scroll back.
export function useScene(approve: (yes: boolean) => void) {
  const track = useRef<HTMLElement>(null);
  useEffect(() => {
    const el = track.current!;
    const still = matchMedia("(prefers-reduced-motion: reduce)");
    const one = (what: string, from: Element = el) => from.querySelector<HTMLElement>(what)!;
    const all = (what: string, from: Element = el) => [...from.querySelectorAll<HTMLElement>(what)];

    const scene = one(".scene");
    const say = one(".say");
    const more = all(".say > :not(h1)");
    const cue = one(".cue");
    const skip = one(".skip");
    const ground = one(".ground");
    const demo = one(".demo");
    const arrive = one(".arrive");
    const bubble = one(".bubble");
    const face = one(".comment .face");
    const light = one(".comment .light");
    const layers = all(".scene li").map((li) => ({
      slab: one(".slab", li),
      edge: one(".edge", li),
      strip: all(".strip", li),
      wire: all(".wire i", li),
      face: one(".face", li),
      about: one(".about", li),
      name: one(".about h2", li),
      text: one(".about p", li),
    }));

    // put writes a style only if it changed.
    const written = new Map<HTMLElement, Record<string, string>>();
    const put = (e: HTMLElement, style: "transform" | "opacity" | "visibility", value: string) => {
      const had = written.get(e) ?? {};
      if (had[style] === value) return;
      written.set(e, had);
      e.style[style] = had[style] = value;
    };
    const fade = (e: HTMLElement, opacity: number) => put(e, "opacity", Math.min(1, Math.max(0, opacity)).toFixed(3));
    const px = (n: number) => n.toFixed(2) + "px";

    let m = {} as Measures;
    let width = 0;
    let height = 0;
    let grow = 1; // How much the window grows in the flight. Its edges leave the stage before the end, so that only the next headline is there.
    const measure = () => {
      const css = getComputedStyle(scene);
      for (const n of names) m[n] = parseFloat(css.getPropertyValue("--" + n));
      width = scene.clientWidth;
      height = scene.clientHeight;
      arrive.style.transformOrigin = `50% ${m.mid}px`;
      const cover = (stage: number, side: number, at: number) => stage / 2 / (side * Math.min(at, 1 - at));
      grow = ((m.phone ? 1.5 : 2) * Math.max(cover(width, m.w, m["at-x"]), cover(height, m.h, m["at-y"]))) / m["size-closed"];
    };

    const show = (s: Moment) => {
      const { focus, open, fly } = s;
      const p = pose(m, s, grow, width);

      fade(say, 1 - s.start * 5);
      put(say, "transform", `translateY(${px(s.start * -60)})`);
      // Nobody can click or focus a link that they cannot see. The headline stays, for screen readers.
      for (const e of more) put(e, "visibility", s.start < 0.2 ? "" : "hidden");
      fade(cue, 1 - s.start * 8);
      const during = Math.min(s.start * 4 - 0.8, 1 - fly * 4);
      fade(skip, during);
      put(skip, "visibility", during > 0 ? "" : "hidden");
      fade(demo, m.phone ? open : 1 - fly * 4);
      fade(bubble, 1 - s.done);
      // The browser cannot draw a very large face in time when the visitor scrolls back. So the plate takes its place, on a phone much earlier.
      // To fade the full face is cheap. To fade what is on it makes the browser draw the face again.
      fade(face, m.phone ? 1 - fly * 4 : 3 - fly * 5);
      if (!m.phone) fade(light, 1 - fly * 4);
      // The next headline lies on the screen of the window. It has its final size and place when the flight ends.
      fade(arrive, fly * 5 - 1.4);
      put(
        arrive,
        "transform",
        `translate(${px(p.atX - width / 2)}, ${px(p.atY - m.mid)}) scale(${(grow ** (fly - 1)).toFixed(4)}) rotateX(${p.tilt.toFixed(3)}deg) rotateZ(${p.spin.toFixed(3)}deg)`,
      );
      fade(ground, 1 - focus * 2 - fly * 4);
      put(
        ground,
        "transform",
        `translate(${px(p.x + 22 * m.u)}, ${px(p.y + 3 * p.step + m.t * sin(p.tilt) + 12 * m.u)}) scale(${(p.size * 0.95).toFixed(4)}) rotateX(${p.tilt.toFixed(3)}deg) rotateZ(${p.spin.toFixed(3)}deg)`,
      );

      layers.forEach((l, i) => {
        const { turn, shift } = s.layers[i];
        const facing = focus * turn;
        const y = m["y-focus"] + shift * m.split;
        put(
          l.slab,
          "transform",
          `translate(${px(mix(p.x, m["x-focus"], focus))}, ${px(mix(p.y + i * p.step, y, focus))}) scale(${mix(p.size, m["size-focus"], facing).toFixed(4)}) ` +
            `rotateX(${(p.tilt * (1 - facing)).toFixed(3)}deg) rotateZ(${(p.spin * (1 - facing)).toFixed(3)}deg)`,
        );
        // While the window is closed, nobody can see the faces of the lower layers. The layers stay, because the browser
        // cannot make all of them again in time when the visitor scrolls back.
        if (i) fade(l.face, s.done === 1 ? 0 : 1);
        fade(l.edge, facing * 5);
        put(l.edge, "transform", `translate3d(${px(10 * m.u * facing)}, ${px(10 * m.u * facing)}, -1px)`);
        for (const e of l.strip) fade(e, open * 12); // In the closed window, no text can shine through a seam.
        for (const e of l.wire) fade(e, (open - 0.9) * 10 - focus * 6);

        if (m.phone) {
          const top = m["y-open"] - 246 * m.u + i * (m.gap + m.t * 0.55);
          fade(l.about, (open * 4 - 3) * (1 - focus * (1 - turn)));
          put(l.about, "transform", `translateY(${px(mix(top, y - m.h / 2 - 92, focus))})`);
          put(l.name, "transform", `scale(${(1 + 0.3 * focus).toFixed(4)})`);
          fade(l.text, facing * 3 - 2);
        } else {
          fade(l.about, Math.min(1, open * 3 - 1.5) * (1 - 0.3 * focus * (1 - turn)));
          put(l.about, "transform", "");
          put(l.name, "transform", "");
          put(l.text, "opacity", "");
        }
      });
    };

    let shown = -1; // The position on the screen follows the scroll position, so that steps of a mouse wheel look smooth.
    let last = 0;
    let frame = 0;
    const draw = (time: number) => {
      frame = 0;
      const screen = el.offsetHeight / (length + 1);
      const goal = Math.min(length, Math.max(0, -el.getBoundingClientRect().top / screen));
      const dt = Math.min(50, time - last);
      last = time;
      const before = shown;
      shown = shown < 0 || Math.abs(goal - shown) < 0.0005 ? goal : shown + (goal - shown) * (1 - Math.exp(-dt / 80));
      if (before < approveAt && shown >= approveAt) approve(true);
      if (before >= waitFrom && shown < waitFrom) approve(false);
      show(at(shown));
      if (shown !== goal) next();
    };
    const next = () => {
      if (frame || still.matches) return;
      frame = requestAnimationFrame(draw);
    };
    // Without movement, scene.css shows the open layers.
    const reset = () => {
      if (still.matches) {
        for (const [e, had] of written) for (const style in had) e.style.removeProperty(style);
        written.clear();
        arrive.style.transformOrigin = "";
        return;
      }
      // The address bar of a phone comes and goes while the visitor scrolls. The scene keeps its size then.
      if (scene.clientWidth !== width || scene.clientHeight !== height) measure();
      next();
    };
    reset();
    addEventListener("scroll", next, { passive: true });
    addEventListener("resize", reset);
    still.addEventListener("change", reset);
    return () => {
      cancelAnimationFrame(frame);
      removeEventListener("scroll", next);
      removeEventListener("resize", reset);
      still.removeEventListener("change", reset);
    };
  }, [approve]);
  return track;
}
