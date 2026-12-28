import { useState } from "react";
import { Bar } from "./Bar";
import { Inside } from "./Inside";
import { First } from "./First";
import { Foot } from "./Foot";

export const repo = "https://github.com/Manas-Sehgxl/devroom";

export function App() {
  const [team, setTeam] = useState(true);
  return (
    <>
      <Bar team={team} setTeam={setTeam} />
      <main id="top">
        <First team={team} />
        <Inside team={team} />
      </main>
      <Foot moves={team} />
    </>
  );
}
