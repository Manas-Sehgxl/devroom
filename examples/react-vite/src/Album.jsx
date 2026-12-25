import { useState } from "react";

export function Album({ album }) {
  const [saved, setSaved] = useState(false);
  return (
    <article className="album">
      <div className="cover" style={{ background: album.colors[0] }}>
        <i style={{ background: album.colors[1] }} />
      </div>
      <h2>{album.title}</h2>
      <p>{album.artist}</p>
      <button className="save" onClick={() => setSaved(!saved)}>
        {saved ? "Saved" : "Save for later"}
      </button>
    </article>
  );
}
