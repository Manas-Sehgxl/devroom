// Draws the keyboard as four layers. Each layer is one group, so scroll.js can lift it.
const WIDTH = 470;
const DEPTH = 206;

const at = (x, y, z) => `${((x - y) * 0.866).toFixed(1)},${((x + y) * 0.5 - z).toFixed(1)}`;
const face = (color, ...points) => `<polygon points="${points.join(" ")}" fill="${color}"/>`;
const line = (color, ...points) => `<polyline points="${points.join(" ")}" fill="none" stroke="${color}" stroke-width="2.2"/>`;

// box draws the left, right and top side of a block.
function box(x, y, w, d, z, h, [top, left, right]) {
  return (
    face(left, at(x, y + d, z + h), at(x + w, y + d, z + h), at(x + w, y + d, z), at(x, y + d, z)) +
    face(right, at(x + w, y, z + h), at(x + w, y + d, z + h), at(x + w, y + d, z), at(x + w, y, z)) +
    face(top, at(x, y, z + h), at(x + w, y, z + h), at(x + w, y + d, z + h), at(x, y + d, z + h))
  );
}

function metalCase() {
  return box(0, 0, WIDTH, DEPTH, 0, 26, ["#2a4fd0", "#1a3493", "#152a78"]) + box(14, 14, WIDTH - 28, DEPTH - 28, 26, 2, ["#1c3aa6", "#1a3493", "#152a78"]);
}

function circuitBoard() {
  let s = box(8, 8, WIDTH - 16, DEPTH - 16, 0, 7, ["#0f8f7c", "#0a6557", "#085046"]);
  for (let i = 0; i < 9; i++) {
    const y = 26 + i * 19;
    s += line("#6fe8d3", at(26, y, 7), at(80 + i * 30, y, 7), at(100 + i * 30, y + 8, 7), at(WIDTH - 30, y + 8, 7));
  }
  const chip = ["#0a2b26", "#061d1a", "#051614"];
  return s + box(150, 80, 64, 46, 7, 8, chip) + box(320, 60, 40, 34, 7, 8, chip);
}

function switches() {
  let s = box(4, 4, WIDTH - 8, DEPTH - 8, 0, 7, ["#8f7bf2", "#5d4cb4", "#4b3c98"]);
  for (let row = 0; row < 4; row++) for (let i = 0; i < 10; i++) s += box(24 + i * 43, 20 + row * 43, 20, 20, 7, 12, ["#ffd75e", "#c79a26", "#a67f1b"]);
  return s;
}

function keycaps() {
  const plain = ["#f6ece6", "#bcc0bb", "#9ba19c"];
  const accent = ["#ff9152", "#c25d26", "#a34b1c"];
  const space = ["#43c0a8", "#33937f", "#2a7a69"];
  let s = "";
  for (let row = 0; row < 4; row++) {
    for (let i = 0; i < 10; ) {
      const wide = row === 3 && i === 3 ? 4 : 1;
      const color = wide === 4 ? space : (row === 0 && i === 0) || (row === 2 && i === 9) ? accent : plain;
      s += box(14 + i * 43.5, 12 + row * 43.5, 43.5 * wide - 6, 37.5, 0, 22, color);
      i += wide;
    }
  }
  return s;
}

document.getElementById("keyboard").innerHTML = `
  <svg viewBox="-190 -350 610 720">
    <g id="case" aria-label="Metal case">${metalCase()}</g>
    <g id="board" aria-label="Circuit board">${circuitBoard()}</g>
    <g id="switches" aria-label="Switches">${switches()}</g>
    <g id="keycaps" aria-label="Keycaps">${keycaps()}</g>
  </svg>`;
