import { useRef, type CSSProperties, type FocusEvent, type ReactNode } from "react";
import { Slab } from "./Slab";
import { length, waitFrom } from "./timeline";

const Cursor = ({ who, name }: { who: string; name: string }) => (
  <span className={`cursor ${who}`}>
    <svg viewBox="0 0 24 26" aria-hidden="true">
      <path d="M2 2l19 9.5-8.4 2.6L9 23z" />
    </svg>
    <b>{name}</b>
  </span>
);

// The page that the demo team builds. The window and the last layer both show it.
const DemoPage = () => (
  <div className="page">
    <p className="title">Monsoon field guide</p>
    <span className="button">Download</span>
  </div>
);

// The button after the change. It covers the old one.
const NewButton = () => (
  <span className="button new" aria-hidden="true">
    Download
  </span>
);

// The drawing on that page: rain above hills.
const Rain = () => (
  <svg className="rain" viewBox="0 0 400 420" aria-hidden="true">
    <path className="cloud" d="M96 128a46 46 0 0 1 8-91 66 66 0 0 1 124-10 52 52 0 0 1 72 48 27 27 0 0 1-4 53z" />
    <path className="drops" d="M120 156l-18 44M170 150l-30 74M222 156l-18 44M268 150l-30 74M316 160l-18 44M92 230l-14 34M196 232l-14 34M292 230l-14 34" />
    <path className="far" d="M0 330q70-70 140-22t130-30 130 30v112H0z" />
    <path className="near" d="M0 380q90-54 190-14t210-26v80H0z" />
  </svg>
);

const accent = "#a996ff";

type Approval = { approved: boolean; approve: (yes: boolean) => void };

// One button for both actions, so that the keyboard focus stays on it.
function ApproveButton({ approved, approve }: Approval) {
  const by = useRef(false); // A pointer starts this focus, not the keyboard.
  // The scene can be closed when the keyboard gets here. Then scroll to the place where the task waits.
  const show = (e: FocusEvent<HTMLElement>) => {
    if (by.current || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const track = e.currentTarget.closest<HTMLElement>(".track")!;
    const screen = track.offsetHeight / (length + 1);
    const now = -track.getBoundingClientRect().top / screen;
    if (now < waitFrom || now > length) scrollTo({ top: scrollY + track.getBoundingClientRect().top + (waitFrom + 0.3) * screen });
  };
  return (
    <button type="button" className="approve" onPointerDown={() => (by.current = true)} onPointerUp={() => (by.current = false)} onFocus={show} onClick={() => approve(!approved)}>
      {approved ? "Undo" : "Approve"}
    </button>
  );
}

const layers: { id: string; name: string; about: string; body: (a: Approval) => ReactNode; wire?: boolean }[] = [
  {
    id: "comment",
    name: "Comment",
    about: "Meera points at the button and writes the way she talks.",
    body: () => (
      <>
        <div className="top" aria-hidden="true">
          <b>Devroom</b>
          <i className="asha">A</i>
          <i className="meera">M</i>
          <i className="agent">Sa</i>
        </div>
        <div className="app">
          <Rain />
          <DemoPage />
          <NewButton />
          <p className="bubble">
            <Cursor who="meera" name="Meera" />
            <span lang="hi-Latn">
              yeh button <br />
              dikhta hi nahi hai
            </span>
          </p>
        </div>
      </>
    ),
  },
  {
    id: "task",
    name: "Task",
    about: "Sarvam writes a clear task. Then it waits for your approval.",
    body: (a) => (
      <>
        <div className="head">
          <i className="meera" aria-hidden="true">
            M
          </i>
          <b>Meera</b>
          <p lang="hi-Latn">yeh button dikhta hi nahi hai</p>
        </div>
        <div className="strip">
          <small className="agent">Sarvam understood</small>
          <p>Make the Download button larger and brighter.</p>
          <ApproveButton {...a} />
        </div>
      </>
    ),
  },
  {
    id: "code",
    name: "Code",
    about: "After you approve, the agent changes these lines.",
    wire: true,
    body: () => (
      <>
        <div className="file" aria-hidden="true">
          <b>style.css</b>
          <pre>{`.guide h1 {\n  font-size: 58px;\n  letter-spacing: -0.03em;\n}`}</pre>
        </div>
        <div className="strip">
          <pre>
            <code>
              <span>.download {"{"}</span>
              <del>{"  padding: 8px 14px;"}</del>
              <ins>{"  padding: 16px 28px;"}</ins>
              <del>{"  background: #2b323a;"}</del>
              <ins>{`  background: ${accent};`}</ins>
            </code>
          </pre>
          <Cursor who="agent" name="Sarvam agent" />
        </div>
      </>
    ),
  },
  {
    id: "site",
    name: "Page",
    about: "Your running app shows the change. Undo brings the old version back.",
    wire: true,
    body: () => (
      <>
        <div className="sitebar" aria-hidden="true">
          <b>Monsoon</b>
          <span>Clouds</span>
          <span>Birds</span>
          <span>Trails</span>
        </div>
        <Rain />
        <div className="strip">
          <DemoPage />
          <NewButton />
        </div>
      </>
    ),
  },
];

export function Scene(a: Approval) {
  return (
    <section className="scene" data-approved={a.approved} aria-label="Demo: how a comment becomes a change">
      <p className="demo">Demo</p>
      <div className="ground" aria-hidden="true" />
      <ol>
        {layers.map((l, i) => (
          <li key={l.id} className={l.id} style={{ "--i": i, zIndex: layers.length - i } as CSSProperties}>
            <div className="about">
              <h2>{l.name}</h2>
              <p>{l.about}</p>
            </div>
            <div className="slab">
              <Slab>{l.body(a)}</Slab>
              {l.wire && (
                <div className="wire" aria-hidden="true">
                  <i className="fall" />
                  <i className="run" />
                </div>
              )}
            </div>
          </li>
        ))}
      </ol>
      <p className="hidden" role="status">
        {a.approved ? "Approved. The agent changed the code, and the Download button on the page is now larger and brighter." : ""}
      </p>
    </section>
  );
}
