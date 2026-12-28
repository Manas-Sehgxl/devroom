import type { CSSProperties } from "react";
import { Install } from "./Install";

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

const dot = (color: string) => ({ "--dot": color }) as CSSProperties;

// The sections after the scene. The camera is in the window now, so they have the color of its screen.
export function Inside() {
  return (
    <div className="inside">
      <section className="words">
        <h2>Write it the way you say it.</h2>
        <p className="lead">Three comments from our example room, and the tasks that Sarvam wrote from them. You can read comments and tasks in the language that you choose.</p>
        <ul>
          {comments.map((c) => (
            <li key={c.says}>
              <div>
                <span className="who" style={dot(people[c.who])}>
                  {c.who}
                </span>
                <p lang="hi-Latn">{c.says}</p>
              </div>
              <div>
                <span className="sarvam">Sarvam understood</span>
                <p>{c.task}</p>
                <span className="by" style={dot(agents[c.by])}>
                  Done by {c.by}
                </span>
              </div>
            </li>
          ))}
        </ul>
      </section>

      <section className="control">
        <h2>No agent starts until you say so.</h2>
        <div className="steps">
          <figure>
            <img src="./pictures/approve.webp" width="419" height="273" loading="lazy" alt="Meera’s comment with the task that Sarvam wrote, and the buttons Send to Sarvam, Edit and Dismiss." />
            <figcaption>
              <h3>Approve</h3>
              <p>A comment never starts an agent. Read the task, edit it if it is wrong, then send it to Sarvam, Claude Code or Codex.</p>
            </figcaption>
          </figure>
          <figure>
            <picture>
              <source media="(max-width: 700px)" srcSet="./pictures/change-small.webp" width="716" height="290" />
              <img src="./pictures/change.webp" width="1079" height="483" loading="lazy" alt="Two lines of scroll.js that the Sarvam agent changed, old and new, with the button Undo the change." />
            </picture>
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

      <section className="notes">
        <picture>
          <source media="(max-width: 700px)" srcSet="./pictures/notes-small.webp" width="528" height="726" />
          <img src="./pictures/notes.webp" width="956" height="726" loading="lazy" alt="Five requests that Sarvam found in a picture of notes. Four of them have their element on the page." />
        </picture>
        <div>
          <h2>
            <span>Your client sends notes. </span>
            <span>You get comments.</span>
          </h2>
          <p>Add a PDF, a Word file or a photo. Sarvam Document AI reads it, and Sarvam 105B puts each request on the element that it is about.</p>
          <p>You check the list before your team gets it.</p>
          <small>We tested this with a printed picture, not yet with real handwriting.</small>
        </div>
      </section>

      <section className="leaves">
        <h2>What leaves your computer, and what stays.</h2>
        <dl>
          <div>
            <dt>Stays with you</dt>
            <dd>
              <p>
                Your Sarvam key. <code>.env</code> files, private keys, credential files and all files that start with a dot. <code>node_modules</code>, <code>.git</code>, lockfiles, build
                output, logs, binary files, files over 384 KB, and all that <code>.gitignore</code> covers.
              </p>
              <p>This list cannot find each secret, so do not write secrets into source files.</p>
            </dd>
          </div>
          <div>
            <dt>Goes to your team</dt>
            <dd>
              <p>Everyone in the room sees comments, cursors and the text of the element under them. Only people who can edit get your source files.</p>
              <p>It is encrypted from computer to computer. The relay in the middle sees the room ID, IP addresses, times and sizes, but no names, comments or code.</p>
            </dd>
          </div>
          <div>
            <dt>Goes to Sarvam</dt>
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
    </div>
  );
}
