import type { CSSProperties } from "react";
import { Install } from "./Install";
import { Approve, Change, Requests } from "./Panels";
import { Team } from "./Team";

const people = { Asha: "#2fc6b0", Karthik: "#a996ff", Meera: "#ff8fb1" };
const agents = { "Sarvam agent": "#ff9152", "Claude Code": "#6cb2ff", Codex: "#b6f04c" };

// All of these are in docs/screenshot.png and docs/change.png.
const comments: { who: keyof typeof people; says: string; task: string; by: keyof typeof agents }[] = [
  { who: "Meera", says: "yahan kitna percent hua woh bhi dikhao", task: "Show the percentage completed alongside “Scene 3 of 5”.", by: "Codex" },
  { who: "Karthik", says: "yeh button dikhta hi nahi, bright karo", task: "Make the “Pre-order” button brighter so it becomes visible.", by: "Claude Code" },
  {
    who: "Asha",
    says: "scroll karte hi sab layers ek saath khul rahi hain, ek ek karke kholo",
    task: "Open the “Keycaps” layers one by one when scrolling instead of all at once.",
    by: "Sarvam agent",
  },
];

const walkers = [
  { who: "meera", name: "Meera" },
  { who: "sarvam-agent", name: "Sarvam agent" },
  { who: "karthik", name: "Karthik" },
];

const dot = (color: string) => ({ "--dot": color }) as CSSProperties;

// The sections after the scene. The camera is in the window now, so they have the color of its screen.
export function Inside({ team }: { team: boolean }) {
  return (
    <div className="inside">
      <section className="words" aria-labelledby="words">
        <ul>
          {comments.map((c) => (
            <li key={c.says}>
              <div>
                <span className="who" style={dot(people[c.who])}>
                  {c.who}
                </span>
                <p lang="hi-Latn" data-point>{c.says}</p>
              </div>
              <div>
                <span className="sarvam">Sarvam understood</span>
                <p data-point>{c.task}</p>
                <span className="by" style={dot(agents[c.by])}>
                  Done by {c.by}
                </span>
              </div>
            </li>
          ))}
        </ul>
      </section>

      <section className="control" id="control">
        <h2 data-point>No agent starts until you say so.</h2>
        <div className="steps">
          <figure>
            <Approve />
            <figcaption>
              <h3>Approve</h3>
              <p>A comment never starts an agent. Read the task, edit it if it is wrong, then send it to Sarvam, Claude Code or Codex.</p>
            </figcaption>
          </figure>
          <figure>
            <Change />
            <figcaption>
              <div>
                <h3>Read</h3>
                <p>See the old and new version of each line that the agent changed.</p>
              </div>
              <div>
                <h3>Undo</h3>
                <p>Take a change back, also later. What other people changed after it stays.</p>
              </div>
            </figcaption>
          </figure>
        </div>
      </section>

      <section className="notes" id="notes">
        <Requests />
        <div>
          <h2 data-point>
            <span>Your client sends notes. </span>
            <span>You get comments.</span>
          </h2>
          <p>Add a PDF, a Word file or a photo. Sarvam Document AI reads it, and Sarvam 105B puts each request on the element that it is about.</p>
          <p>You check the list before your team gets it.</p>
          <small>We tested this with a printed picture, not yet with real handwriting.</small>
        </div>
      </section>

      <section className="leaves" id="leaves">
        <h2 data-point>What leaves your computer, and what stays.</h2>
        <dl>
          <div>
            <dt data-point>Stays with you</dt>
            <dd>
              <p>
                Your Sarvam key. <code>.env</code> files, private keys, credential files and all files that start with a dot. <code>node_modules</code>, <code>.git</code>, lockfiles, build
                output, logs, binary files, files over 384 KB, and all that <code>.gitignore</code> covers.
              </p>
              <p>This list cannot find each secret, so do not write secrets into source files.</p>
            </dd>
          </div>
          <div>
            <dt data-point>Goes to your team</dt>
            <dd>
              <p>Everyone in the room sees comments, cursors and the text of the element under them. Only people who can edit get your source files.</p>
              <p>It is encrypted from computer to computer. The relay in the middle sees the room ID, IP addresses, times and sizes, but no names, comments or code.</p>
            </dd>
          </div>
          <div>
            <dt data-point>Goes to Sarvam</dt>
            <dd>
              <p>If the host has a key: the comments, tasks and replies of everyone in the room. Also file names and the files that the Sarvam agent opens.</p>
              <p>
                Only if you use them: your voice recording, the lines around a conflict, and a document that you add, with the visible text of the page. Sarvam can keep documents for up to 45
                days.
              </p>
            </dd>
          </div>
        </dl>
        <p className="lead">No one has done an independent security review yet. Use Devroom with people you trust.</p>
      </section>

      <Install />
      {team && <Team people={walkers} />}
    </div>
  );
}
