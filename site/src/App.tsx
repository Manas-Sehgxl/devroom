import { Inside } from "./Inside";
import { First } from "./First";
import { Foot } from "./Foot";
import { Theme } from "./Theme";

export const repo = "https://github.com/Manas-Sehgxl/devroom";

export function App() {
  return (
    <>
      <header className="bar">
        <a className="logo" href="#top">
          Devroom
        </a>
        <nav aria-label="Main">
          <a href={repo}>GitHub</a>
          <Theme />
        </nav>
      </header>
      <main id="top">
        <First />
        <Inside />
      </main>
      <Foot />
    </>
  );
}
