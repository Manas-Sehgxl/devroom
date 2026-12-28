import { repo } from "./App";
import { Word } from "./Word";

const docs = [
  ["Architecture", "architecture"],
  ["Security", "security"],
  ["Agents", "agents"],
  ["Invites and relays", "relay"],
];

export function Foot({ moves }: { moves: boolean }) {
  return (
    <footer>
      <div className="end">
        <div>
          <h2>Everyone has a comment.</h2>
          <a className="get" href={`${repo}/releases/latest`}>
            Download Devroom
          </a>
        </div>
        <div>
          <nav aria-label="More">
            <a href={repo}>GitHub</a>
            {docs.map(([name, file]) => (
              <a key={file} href={`${repo}/blob/main/docs/${file}.md`}>
                {name}
              </a>
            ))}
            <a href={`${repo}/blob/main/LICENSE`}>MIT license</a>
          </nav>
          <p>
            An entry for the <a href="https://www.sarvam.ai/year-end-hackathon">Sarvam Year-End Hackathon</a>.
            <span className="hint"> The word below is a demo: click a letter to break it, and the team repairs it.</span>
          </p>
        </div>
      </div>
      <Word moves={moves} />
    </footer>
  );
}
