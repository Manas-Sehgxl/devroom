// Moves the scene when the page scrolls. A scroll position goes from 0 (top) to 1 (end).

// Each layer starts to lift at "from" and is fully open at "to".
const layers = [
  { id: "keycaps", closed: 46, open: 345, from: 0.05, to: 0.5 },
  { id: "switches", closed: 32, open: 215, from: 0.05, to: 0.5 },
  { id: "board", closed: 26, open: 112, from: 0.05, to: 0.5 },
];

// The headline fades out between these two positions.
const headline = { from: 0.48, to: 0.54 };

const scenes = 5;

// part tells how far a scroll position is between two others, from 0 to 1.
const part = (now, from, to) => Math.min(1, Math.max(0, (now - from) / (to - from)));
const smooth = (t) => t * t * (3 - 2 * t);

function update() {
  const end = Math.max(1, document.documentElement.scrollHeight - window.innerHeight);
  const now = window.scrollY / end;

  for (const layer of layers) {
    const lift = layer.closed + (layer.open - layer.closed) * smooth(part(now, layer.from, layer.to));
    document.getElementById(layer.id).setAttribute("transform", `translate(0 ${-lift})`);
  }

  document.querySelector(".words").style.opacity = 1 - part(now, headline.from, headline.to);
  document.getElementById("bar").style.width = `${now * 100}%`;
  document.getElementById("count").textContent = `Scene ${Math.min(scenes, Math.floor(now * scenes) + 1)} of ${scenes}`;
}

window.addEventListener("scroll", update, { passive: true });
window.addEventListener("resize", update);
update();
