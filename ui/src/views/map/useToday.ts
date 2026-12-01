import dayjs from "dayjs";
import { useEffect, useState } from "react";

/** How often the clock is looked at to notice that the day has changed. */
export const TODAY_CHECK_INTERVAL_MS = 10 * 60 * 1000;

const startOfToday = () => dayjs().startOf("day").valueOf();

/**
 * The start of the current day (epoch milliseconds), re-checked every ten minutes so a map left
 * open on a dashboard moves on at midnight. The value only changes when the day does, so
 * consumers re-render once a day, not on every check.
 */
export function useToday(): number {
  const [today, setToday] = useState(startOfToday);

  useEffect(() => {
    const id = setInterval(() => setToday(startOfToday()), TODAY_CHECK_INTERVAL_MS);

    return () => clearInterval(id);
  }, []);

  return today;
}
