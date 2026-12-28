import dayjs from "dayjs";
import { useEffect, useState } from "react";

/**
 * Slack added to the midnight timer: it keeps a timer that fires early (timers are not exact, and
 * the clock can be adjusted) from landing before midnight and re-arming for the same day. Nobody
 * notices the labels changing a few seconds late.
 */
export const MIDNIGHT_SLACK_MS = 5000;

const startOfToday = () => dayjs().startOf("day").valueOf();

/** Milliseconds until the next local midnight (DST-safe: the next day is computed by the calendar). */
const untilNextDay = () => dayjs().add(1, "day").startOf("day").diff(dayjs());

/**
 * The start of the current day (epoch milliseconds). A timer set for the next midnight moves it
 * on, so a map left open on a dashboard rolls over to the new day without polling. The value only
 * changes when the day does, so consumers re-render once a day.
 *
 * Each firing re-reads the clock and arms the next timer from it, so a timer that fires late (a
 * suspended machine) or early still ends up on the right day.
 */
export function useToday(): number {
  const [today, setToday] = useState(startOfToday);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;

    const arm = () => {
      timer = setTimeout(() => {
        setToday(startOfToday());
        arm();
      }, untilNextDay() + MIDNIGHT_SLACK_MS);
    };
    arm();

    return () => clearTimeout(timer);
  }, []);

  return today;
}
