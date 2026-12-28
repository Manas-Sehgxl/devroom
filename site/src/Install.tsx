import { useRef, useState } from "react";
import { repo } from "./App";

const script = "https://raw.githubusercontent.com/Manas-Sehgxl/devroom/main/install.sh";
const command = `curl -fsSL ${script} | sh`;

export function Install() {
  const [note, setNote] = useState("");
  const code = useRef<HTMLElement>(null);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setNote("Copied");
    } catch {
      // Some browsers do not let a page copy. Then the visitor only has to press the keys.
      getSelection()?.selectAllChildren(code.current!);
      setNote("Press Ctrl+C");
    }
    setTimeout(() => setNote(""), 2000);
  };
  return (
    <section className="install" id="install">
      <h2 data-point>Install Devroom.</h2>
      <h3>Windows</h3>
      <div className="windows">
        <a className="get" data-point href={`${repo}/releases/latest/download/DevroomSetup.exe`}>
          Download DevroomSetup.exe
        </a>
        <p>The file has no paid signature yet, so Windows can show a warning. Choose “More info”, then “Run anyway”.</p>
      </div>
      <h3>Linux and macOS</h3>
      <div className="command" data-point>
        <code ref={code}>
          curl -fsSL <span>{script}</span> | sh
        </code>
        <button type="button" onClick={copy}>
          {note || "Copy"}
        </button>
        <span className="hidden" role="status">
          {note}
        </span>
      </div>
      <p>
        <a href={`${repo}/releases/latest`}>All downloads</a> include .rpm and .deb files, with checksums.
      </p>
      <div className="after">
        <div>
          <h3>Then</h3>
          <p>
            Open Devroom, choose your project folder, and add your <a href="https://dashboard.sarvam.ai">Sarvam API key</a>. Click Invite, and send the command to a teammate.
          </p>
        </div>
        <div>
          <h3>What we tested</h3>
          <p>
            Devroom is an early version. We use it on Linux with Chrome. GitHub installs, opens and closes each release on Windows, Ubuntu and macOS, but no person has used the window on
            Windows or macOS yet.
          </p>
        </div>
      </div>
    </section>
  );
}
