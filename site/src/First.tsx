import { useState, type CSSProperties } from "react";
import { repo } from "./App";
import { Scene } from "./Scene";
import { length } from "./timeline";
import { useScene } from "./useScene";

const headline = ["Comment on localhost.", "Get the fix."];

export function First() {
  const [approved, approve] = useState(false);
  const track = useScene(approve);
  return (
    <section className="track" ref={track} style={{ "--length": length } as CSSProperties}>
      <div className="stage">
        <div className="say">
          <h1>
            {headline.map((s) => (
              <span key={s}>{s} </span>
            ))}
          </h1>
          <p>
            Devroom puts your team’s cursors and comments on your running dev server. Sarvam 105B turns “yeh button dikhta hi nahi hai” into a clear task. You approve it, and an
            agent edits the code.
          </p>
          <a className="get" href={`${repo}/releases/latest`}>
            Download Devroom
          </a>
          <small>Early version, for Windows, Linux and macOS</small>
        </div>
        <Scene approved={approved} approve={approve} />
      </div>
    </section>
  );
}
