import { useState, type CSSProperties } from "react";
import { repo } from "./App";
import { Scene } from "./Scene";
import { Team } from "./Team";
import { length } from "./timeline";
import { useScene } from "./useScene";

const headline = ["Comment on localhost.", "Get the fix."];

export function First({ team }: { team: boolean }) {
  const [approved, approve] = useState(false);
  const track = useScene(approve);
  return (
    <section className="track" ref={track} style={{ "--length": length } as CSSProperties}>
      <div className="stage">
        <div className="say">
          <h1>
            {headline.map((s) => (
              <span key={s} data-point>{s} </span>
            ))}
          </h1>
          <p>
            Devroom puts your team’s cursors and comments on your running dev server. Sarvam 105B turns “yeh button dikhta hi nahi hai” into a clear task. You approve it, and an
            agent edits the code.
          </p>
          <a className="get" data-point href={`${repo}/releases/latest`}>
            Download Devroom
          </a>
          <small>Early version, for Windows, Linux and macOS</small>
          {team && <Team people={[{ who: "asha", name: "Asha" }]} />}
        </div>
        <p className="cue" aria-hidden="true">
          Scroll to open the window
        </p>
        <a className="skip" href="#examples">
          Skip the demo
        </a>
        <Scene approved={approved} approve={approve} />
        {/* The next headline. It is in the window, and the camera flies to it. */}
        <div className="arrive">
          <h2 id="words">Write it the way you say it.</h2>
          <p>Three comments from our example room, and the tasks that Sarvam wrote from them. You can read comments and tasks in the language that you choose.</p>
        </div>
      </div>
      <span id="examples" />
    </section>
  );
}
