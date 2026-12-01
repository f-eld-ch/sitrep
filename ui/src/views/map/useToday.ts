import dayjs from "dayjs";
import { useEffect, useState } from "react";

const startOfToday = () => dayjs().startOf("day").valueOf();

/** Milliseconds until the next local midnight (DST-safe: the next day is computed by the calendar). */
const untilNextDay = () => dayjs().add(1, "day").startOf("day").diff(dayjs());

/**
 * The start of the current day (epoch milliseconds). A timer set for the next midnight moves it
 * on, so a map left open on a dashboard rolls over to the new day without polling. The value only
 * changes when the day does, so consumers re-render once a day.
 *
 * Each firing re-reads the clock and arms the next timer from it, so a timer that fires late (a
 * suspended machine) or marginally early still ends up on the right day.
 */
export function useToday(): number {
  const [today, setToday] = useState(startOfToday);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;

    const arm = () => {
      // The extra millisecond keeps an early-firing timer from landing before midnight.
      timer = setTimeout(() => {
        setToday(startOfToday());
        arm();
      }, untilNextDay() + 1);
    };
    arm();

    return () => clearTimeout(timer);
  }, []);

  return today;
}
