import { useEffect, useRef } from "react";

export const agentColor: Record<string, string> = { sarvam: "#ff9152", claude: "#6cb2ff", codex: "#9bd66b", cursor: "#ffd75e" };
export const colorOf = (kind = "") => agentColor[kind] ?? "#c3d0d4";

export function Avatar({ name, color, agent, small }: { name: string; color: string; agent?: boolean; small?: boolean }) {
  return (
    <span aria-hidden className={`av${agent ? " sq" : ""}${small ? " sm" : ""}`} style={{ background: color }}>
      {agent ? name.slice(0, 2) : ([...name.trim()][0]?.toUpperCase() ?? "?")}
    </span>
  );
}

// useAway closes a popover on a click outside it, or on Escape.
export function useAway<T extends HTMLElement>(open: boolean, close: () => void) {
  const ref = useRef<T>(null);
  useEffect(() => {
    if (!open) return;
    const down = (e: PointerEvent) => !ref.current?.contains(e.target as Node) && close();
    const key = (e: KeyboardEvent) => e.key === "Escape" && close();
    addEventListener("pointerdown", down);
    addEventListener("keydown", key);
    addEventListener("blur", close); // A click in the app moves the focus to its frame.
    return () => {
      removeEventListener("pointerdown", down);
      removeEventListener("keydown", key);
      removeEventListener("blur", close);
    };
  });
  return ref;
}
