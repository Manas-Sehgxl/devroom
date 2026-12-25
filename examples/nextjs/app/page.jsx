import Link from "next/link";
import { Packing } from "./packing";

const treks = [
  { name: "Kudremukh", days: 1, height: "1,894 m", when: "October to February" },
  { name: "Har Ki Dun", days: 7, height: "3,566 m", when: "April to June" },
  { name: "Valley of Flowers", days: 6, height: "3,658 m", when: "July and August" },
];

export default function Page() {
  return (
    <main>
      <h1>Trek Notes</h1>
      <p>Plans for the next walk, and what to carry.</p>
      <ul className="treks">
        {treks.map((t) => (
          <li key={t.name}>
            <h2>{t.name}</h2>
            <span>{t.days === 1 ? "1 day" : `${t.days} days`}</span>
            <span>{t.height}</span>
            <span>{t.when}</span>
          </li>
        ))}
      </ul>
      <Packing />
      <Link href="/about">About these notes</Link>
    </main>
  );
}
