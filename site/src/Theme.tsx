import { useEffect, useState } from "react";

// The page is dark. A visitor can choose light, and index.html applies that choice before the first paint.
export function Theme() {
  const [light, setLight] = useState(false);
  useEffect(() => setLight(document.documentElement.dataset.theme === "light"), []);
  const change = () => {
    const theme = light ? "dark" : "light";
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem("theme", theme);
    } catch {} // A private window can refuse this. The choice then lasts until the page closes.
    setLight(!light);
  };
  return (
    <button className="theme" onClick={change} aria-label={light ? "Use dark colors" : "Use light colors"}>
      <svg viewBox="0 0 24 24" aria-hidden="true">
        {light ? (
          <path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z" />
        ) : (
          <path d="M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
        )}
      </svg>
    </button>
  );
}
