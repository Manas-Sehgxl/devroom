import { useEffect, useRef, useState, type CSSProperties } from "react";
import { Cursor } from "./Cursor";

// The name of the product, as a page that the team repairs. A letter breaks, a person writes a comment,
// somebody approves the task, and the agent repairs the letter. This is a demo: nothing goes to Sarvam.
const letters = [
  { is: "D", broken: "translateY(0) scale(0.42)", says: "D itna chhota kyun hai?", task: "Make the D as large as the other letters." },
  { is: "e", broken: "translate(0.07em, 0.03em) rotate(52deg)", says: "yeh e gir raha hai", task: "Straighten the e." },
  { is: "v", broken: "translateY(0.3em)", says: "v neeche chala gaya, upar lao", task: "Move the v up to the line." },
  { is: "r", broken: "scaleX(-1)", says: "r ulta hai", task: "Turn the r around." },
  { is: "o", broken: "scale(1)", fades: true, says: "yeh o dikhta hi nahi hai", task: "Make the first o visible." },
  { is: "o", broken: "translateY(-0.3em) rotate(-14deg)", says: "doosra o upar kyun udd raha hai?", task: "Bring the second o down." },
  { is: "m", broken: "rotate(180deg)", says: "m ulta pada hai, seedha karo", task: "Turn the m the right way up." },
];
const people = [
  { who: "meera", name: "Meera" },
  { who: "karthik", name: "Karthik" },
];
const asha = { who: "asha", name: "Asha" };

type Step = "rest" | "point" | "ask" | "approve" | "repair";
type Job = { at: number; person: number; step: Step };
const rest: Job = { at: -1, person: 1, step: "rest" }; // Meera is the next person.

export function Word({ moves }: { moves: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  const [broken, setBroken] = useState<number[]>([]);
  const [job, setJob] = useState(rest);
  const [here, setHere] = useState(false);
  const [calm, setCalm] = useState(true);
  const [place, setPlace] = useState({ x: 0, wide: 0 });
  const runs = moves && here && !calm;

  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    setCalm(false);
    setBroken([1, 5]);
    const seen = new IntersectionObserver(([e]) => setHere(e.isIntersecting), { threshold: 0.35 });
    seen.observe(ref.current!);
    return () => seen.disconnect();
  }, []);

  // One timer for the next step. A comment never starts the agent: the step "approve" waits for a click,
  // and if the visitor does not click, Asha does.
  useEffect(() => {
    if (!runs) {
      setJob(rest);
      if (!moves) setBroken([]);
      return;
    }
    const { at, person, step } = job;
    const next: Record<Step, [number, () => void]> = {
      rest: [
        broken.length ? 900 : 2600,
        () => {
          if (!broken.length) return setBroken([Math.floor(Math.random() * letters.length)]);
          const letter = ref.current!.querySelectorAll<HTMLElement>(".glyph")[broken[0]];
          setPlace({ x: letter.offsetLeft + letter.offsetWidth / 2, wide: ref.current!.clientWidth });
          setJob({ at: broken[0], person: (person + 1) % people.length, step: "point" });
        },
      ],
      point: [1500, () => setJob({ at, person, step: "ask" })],
      ask: [3600, () => setJob({ at, person, step: "approve" })],
      approve: [1100, () => setJob({ at, person, step: "repair" })],
      repair: [
        1900,
        () => setJob({ at: -1, person, step: "rest" }),
      ],
    };
    if (step === "repair") setBroken((b) => b.filter((n) => n !== at));
    const [wait, then] = next[step];
    const timer = setTimeout(then, wait);
    return () => clearTimeout(timer);
  }, [job, runs, moves, broken.length === 0]);

  const { at, step } = job;
  const person = people[job.person];
  const letter = letters[at];
  // The comment stays inside the page: on the right half it opens to the left.
  const right = place.x > place.wide / 2;
  const asks = step === "ask" || step === "approve" || step === "repair";
  const approved = step === "approve" || step === "repair";
  return (
    <div className="giant" ref={ref} aria-hidden="true" data-live={!calm && moves}>
      <div className="letters">
        {letters.map((l, i) => (
          <span
            key={i}
            className={`glyph ${i === at ? (approved ? "agent" : person.who) : ""}`}
            onClick={() => runs && i !== at && setBroken((b) => (b.includes(i) ? b : [...b, i]))}
            style={broken.includes(i) ? { transform: l.broken, opacity: l.fades ? 0.16 : 1 } : undefined}
          >
            {l.is}
          </span>
        ))}
      </div>
      <div className={`talk ${right ? "left" : ""}`} data-shown={step !== "rest"} style={{ "--x": `${right ? place.wide - place.x : place.x}px` } as CSSProperties}>
        <Cursor {...person} />
        <div className="speech">
          <p lang="hi-Latn" data-up={asks}>{letter?.says}</p>
          <div className="asks" data-shown={asks}>
            <small>Sarvam understood</small>
            <strong>{letter?.task}</strong>
            <span className="yes" data-done={approved} onClick={() => step === "ask" && setJob({ ...job, step: "approve" })}>
              {approved ? "Approved" : "Approve"}
              <span className="hand" data-shown={asks}>
                <Cursor {...asha} />
              </span>
            </span>
          </div>
        </div>
      </div>
      <div className="fixer" data-shown={approved} style={{ "--x": `${place.x}px` } as CSSProperties}>
        <Cursor who="agent" name="Sarvam agent" />
      </div>
    </div>
  );
}
