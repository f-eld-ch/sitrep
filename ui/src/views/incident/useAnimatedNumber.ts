import { useEffect, useRef, useState } from "react";

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    !!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches
  );
}

/**
 * Eases a number toward its target instead of jumping, so a progress bar that the server only
 * updates now and then (once per batch of events, once per poll) still moves smoothly. The longer
 * the way, the longer it takes (baseMs plus msPerPoint for each point), so a big jump is a visible
 * run and a small correction is quick.
 */
export function useAnimatedNumber(
  target: number,
  { baseMs = 400, msPerPoint = 25 }: { baseMs?: number; msPerPoint?: number } = {},
): number {
  const [value, setValue] = useState(target);
  const current = useRef(target);
  const reduceMotion = prefersReducedMotion();

  useEffect(() => {
    if (reduceMotion) return;

    const from = current.current;
    const durationMs = baseMs + Math.abs(target - from) * msPerPoint;
    const start = performance.now();
    let frame = 0;

    const step = (now: number) => {
      const t = durationMs <= 0 ? 1 : Math.min((now - start) / durationMs, 1);
      // Ease out: quick at first, settling gently.
      const next = from + (target - from) * (1 - (1 - t) ** 3);

      current.current = next;
      setValue(next);

      if (t < 1) frame = requestAnimationFrame(step);
    };

    frame = requestAnimationFrame(step);

    return () => cancelAnimationFrame(frame);
  }, [target, baseMs, msPerPoint, reduceMotion]);

  // Someone who asked for less motion gets the value as it is.
  return reduceMotion ? target : value;
}

/**
 * A value that, while `active`, creeps on from `from` by `pointsPerSecond` until it reaches
 * `ceiling` and then holds there, for work whose end cannot be predicted: it shows that something is
 * happening. When not active it is `from`.
 */
export function useCreep(
  from: number,
  ceiling: number,
  active: boolean,
  pointsPerSecond = 1,
): number {
  const [elapsedMs, setElapsedMs] = useState(0);

  useEffect(() => {
    if (!active) return;

    const start = performance.now();
    const id = setInterval(() => setElapsedMs(performance.now() - start), 250);

    return () => {
      clearInterval(id);
      setElapsedMs(0);
    };
  }, [active]);

  return active ? Math.min(from + (pointsPerSecond * elapsedMs) / 1000, ceiling) : from;
}
