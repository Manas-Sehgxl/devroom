import { repo } from "./App";

const docs = [
  ["Architecture", "architecture"],
  ["Security", "security"],
  ["Agents", "agents"],
  ["Invites and relays", "relay"],
];

export function Foot() {
  return (
    <footer>
      <p>
        <a className="logo" href="#top">
          Devroom
        </a>
        <span>
          An entry for the <a href="https://www.sarvam.ai/year-end-hackathon">Sarvam Year-End Hackathon</a>.
        </span>
      </p>
      <nav aria-label="More">
        <a href={repo}>GitHub</a>
        {docs.map(([name, file]) => (
          <a key={file} href={`${repo}/blob/main/docs/${file}.md`}>
            {name}
          </a>
        ))}
        <a href={`${repo}/blob/main/LICENSE`}>MIT license</a>
      </nav>
    </footer>
  );
}
