// Says how the scene looks at each scroll position. It has no memory, so scrolling back runs it backwards.

// The parts of the scene, in screens of scroll.
const open = 1; // The window opens into four layers.
const look = 0.25; // All layers stay still.
const turn = 0.55; // A layer turns to face the visitor.
const read = 0.45; // It stays still, so that people can read it.
const wait = 0.6; // All layers are open again, and the task waits for approval.
const after = 1; // The visitor sees the change.
const close = 0.8; // The layers become one window again.
const fly = 1.4; // The camera moves into the window.
const count = 4;

const focusFrom = open + look;
const focusTo = focusFrom + count * (turn + read);
export const waitFrom = focusTo + turn;
export const approveAt = waitFrom + wait; // Here the scene approves the task, if the visitor did not.
const closeFrom = approveAt + after;
const flyFrom = closeFrom + close * 0.6;
export const length = flyFrom + fly; // screens of scroll in total

const clamp = (x: number) => Math.min(1, Math.max(0, x));
const smooth = (x: number) => ((x = clamp(x)), x * x * (3 - 2 * x));
const part = (now: number, from: number, size: number) => smooth((now - from) / size);

export type Layer = {
  turn: number; // 1: this is the layer that faces the visitor.
  shift: number; // The place below (+) or above (-) the layer that faces the visitor.
};

export type Moment = {
  start: number; // 1: the headline is gone.
  open: number; // 0: one window. 1: four layers.
  focus: number; // 0: the layers are in their open places. 1: one layer faces the visitor.
  done: number; // 1: the comment is done, and the window is closed again.
  fly: number; // 1: the camera is in the window.
  level: number; // 1: the window is flat. This is earlier than the end of the flight.
  layers: Layer[];
};

export function at(now: number): Moment {
  // Which layer faces the visitor. Between two layers this is not a whole number.
  let current = 0;
  for (let i = 1; i < count; i++) current += part(now, focusFrom + i * (turn + read), turn);
  const start = part(now, 0, open);
  const done = part(now, closeFrom, close);
  return {
    start,
    open: start - done,
    focus: part(now, focusFrom, turn) - part(now, focusTo, turn),
    done,
    fly: part(now, flyFrom, fly),
    level: part(now, flyFrom, fly * 0.75),
    layers: Array.from({ length: count }, (_, i) => {
      const d = i - current;
      const over = Math.max(0, Math.abs(d) - 1); // Layers that are further away lie close together.
      return { turn: Math.max(0, 1 - Math.abs(d)), shift: Math.sign(d) * (Math.min(1, Math.abs(d)) + over * 0.09) };
    }),
  };
}
