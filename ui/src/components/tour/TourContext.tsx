import { useBooleanFlagValue } from "@openfeature/react-sdk";
import { useRecordTourCompletion, useTourCompletions } from "api";
import type { Driver } from "driver.js";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useTranslation } from "react-i18next";
import { startTour } from "./startTour";
import type { Tour } from "./tour";

export interface TourContextValue {
  /** The tour of the page on screen; null when the page has none or tours are switched off. */
  tour: Tour | null;
  /** Makes a tour the current one; returns the function that removes it again. */
  register: (tour: Tour) => () => void;
  /** Starts the current tour from its first step. */
  start: () => void;
}

export const TourContext = createContext<TourContextValue>({
  tour: null,
  register: () => () => {},
  start: () => {},
});

/** Holds the tour of the page on screen, starts it on the first visit and records its completion. */
export const TourProvider = ({ children }: { children: ReactNode }) => {
  // The guided tours are being rolled out; remove the flag once they are released to everyone.
  const enabled = useBooleanFlagValue("ui-tour", false);
  const { t } = useTranslation();
  const [record] = useRecordTourCompletion();
  const [registered, setRegistered] = useState<Tour | null>(null);
  const running = useRef<{ tour: Tour; driver: Driver } | null>(null);
  // The tours started on their own in this session, so one is not offered twice while it is stored.
  const offered = useRef(new Set<string>());

  const tour = enabled ? registered : null;

  const register = useCallback((next: Tour) => {
    setRegistered(next);
    return () => {
      if (running.current?.tour === next) {
        running.current.driver.destroy();
        running.current = null;
      }
      setRegistered((current) => (current === next ? null : current));
    };
  }, []);

  const start = useCallback(() => {
    if (!tour) return;
    running.current?.driver.destroy();
    const driver = startTour(tour, t, () => {
      if (running.current?.tour === tour) running.current = null;
      // Closing a tour early completes it too. If storing fails, it starts again after a reload.
      void record({ tourId: tour.id, version: tour.version }).catch(() => {});
    });
    running.current = { tour, driver };
  }, [tour, t, record]);

  const startOnce = useCallback(() => {
    if (!tour) return;
    const key = `${tour.id}@${tour.version}`;
    if (offered.current.has(key)) return;
    offered.current.add(key);
    start();
  }, [tour, start]);

  // A running tour goes away with the flag, without being recorded: the user did not end it.
  useEffect(() => {
    if (enabled) return;
    running.current?.driver.destroy();
    running.current = null;
  }, [enabled]);

  useEffect(() => () => running.current?.driver.destroy(), []);

  const value = useMemo(() => ({ tour, register, start }), [tour, register, start]);

  return (
    <TourContext.Provider value={value}>
      {children}
      {tour && <AutoStart tour={tour} startOnce={startOnce} />}
    </TourContext.Provider>
  );
};

/**
 * Starts a tour the user has not completed in its current version. Mounted only while there is a
 * tour, so the completions are fetched only when tours are on and the page has one.
 */
function AutoStart({ tour, startOnce }: { tour: Tour; startOnce: () => void }) {
  const completions = useTourCompletions();

  useEffect(() => {
    if (completions.status !== "ready") return;
    const completed = completions.data.completions.find((c) => c.tourId === tour.id);
    if (completed && completed.version >= tour.version) return;
    startOnce();
  }, [completions, tour, startOnce]);

  return null;
}

/**
 * Makes `tour` the tour of the calling page while it is on screen. Define the tour outside the
 * component, so it stays the same object between renders.
 */
export function useTour(tour: Tour) {
  const { register } = useContext(TourContext);
  useEffect(() => register(tour), [register, tour]);
}
