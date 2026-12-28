import { repo } from "./App";
import { Crowd } from "./Crowd";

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
            An entry for the <a href="https://www.sarvam.ai/year-end-hackathon">Sarvam Year-End Hackathon</a>. The people are <a href="https://www.openpeeps.com">Open Peeps</a> by Pablo
            Stanley.
          </p>
        </div>
      </div>
      <Crowd moves={moves} />
    </footer>
  );
}
