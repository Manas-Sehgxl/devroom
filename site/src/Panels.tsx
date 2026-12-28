import type { ReactNode } from "react";

// Parts of the Devroom window, drawn again in HTML so that they are sharp on each screen.
// Their text is the text in docs/change.png and docs/notes.png.

const Panel = ({ name, about, children }: { name: string; about: string; children: ReactNode }) => (
  <div className={`panel ${name}`} role="img" aria-label={about}>
    {children}
  </div>
);

export const Approve = () => (
  <Panel name="ask" about="Meera’s comment with the task that Sarvam wrote, and the buttons Send to Sarvam, Edit and Dismiss.">
    <div className="from">
      <i>M</i>
      <b>Meera</b>
      <span>Every layer, on purpose.</span>
    </div>
    <p>heading padhne se pehle hi gayab ho jaati hai</p>
    <div data-point>
      <em>Sarvam understood</em>
      <strong>Prevent the heading "Every layer, on purpose." from disappearing before reading.</strong>
    </div>
    <div className="buttons">
      <span className="send" data-point>
        Send to Sarvam
      </span>
      <span className="edit" data-point>
        Edit
      </span>
      <span>Dismiss</span>
    </div>
  </Panel>
);

// Gives strings and numbers their colors.
const paint = (code: string) => code.split(/("[^"]*"|\b\d[\d.]*)/).map((s, i) => (i % 2 ? <span key={i} className={s[0] === '"' ? "text" : "number"}>{s}</span> : s));

const layer = (id: string, closed: number, open: number, to: string) => `{ id: "${id}", closed: ${closed}, open: ${open}, from: 0.05, to: ${to} },`;
const lines: [number | "", string, string][] = [
  [3, "note", '// Each layer starts to lift at "from" and is fully open at "to".'],
  [4, "", "const layers = ["],
  ["", "old in", layer("keycaps", 46, 345, "0.5")],
  ["", "old in", layer("switches", 32, 215, "0.5")],
  [5, "fresh in", layer("keycaps", 46, 345, "0.25")],
  [6, "fresh in", layer("switches", 32, 215, "0.4")],
  [7, "in", layer("board", 26, 112, "0.5")],
  [8, "", "];"],
];

export const Change = () => (
  <Panel name="change" about="Two lines of scroll.js that the Sarvam agent changed, old and new, with the button Undo the change.">
    <div className="what">
      <div>
        <b>Open the "Keycaps" layers one by one when scrolling instead of all at once.</b>
        <small>Sarvam agent</small>
      </div>
      <span className="edit" data-point>
        Undo the change
      </span>
    </div>
    <div className="name">scroll.js</div>
    <div className="lines">
      {lines.map(([n, kind, code], i) => (
        <div key={i} className={kind} data-point={kind.startsWith("fresh") ? "" : undefined}>
          <span>{n}</span>
          <code>{kind === "note" ? code : paint(code)}</code>
        </div>
      ))}
    </div>
  </Panel>
);

const requests = [
  ["Pre-order button dikhta hi nahi, bada karo", "Pre-order"],
  ["keycaps ka orange thoda halka karo", "Keycaps"],
  ["heading bahut jaldi gayab ho jaati hai", "Every layer, on purpose."],
  ["'Specs' ko 'Tech specs' likho", "Specs"],
  ["ek dark / light switch bhi chahiye", ""],
];

export const Requests = () => (
  <Panel name="requests" about="Five requests that Sarvam found in a picture of notes. Four of them have their element on the page.">
    <h4>5 requests in notes.png</h4>
    {requests.map(([says, on]) => (
      <div key={says} className="request">
        <svg viewBox="0 0 20 20">
          <rect width="20" height="20" rx="4" />
          <path d="M5 10.5l3.4 3.4L15 6.6" />
        </svg>
        <div>
          <p data-point>{says}</p>
          {on ? <span data-point>{on}</span> : <small>Not on an element of this page</small>}
        </div>
      </div>
    ))}
    <div className="buttons">
      <span className="add" data-point>
        Add 5 comments
      </span>
      <span>Cancel</span>
    </div>
  </Panel>
);
