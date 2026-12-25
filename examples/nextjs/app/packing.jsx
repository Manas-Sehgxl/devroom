"use client";
import { useState } from "react";

export function Packing() {
  const [done, setDone] = useState([]);
  const items = ["Rain jacket", "Head torch", "Two litres of water", "First aid kit"];
  const flip = (i) => setDone(done.includes(i) ? done.filter((x) => x !== i) : [...done, i]);
  return (
    <section className="packing">
      <h2>Packing list</h2>
      {items.map((i) => (
        <label key={i}>
          <input type="checkbox" checked={done.includes(i)} onChange={() => flip(i)} />
          {i}
        </label>
      ))}
      <p>
        {done.length} of {items.length} packed
      </p>
    </section>
  );
}
