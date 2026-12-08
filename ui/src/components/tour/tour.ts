import type { Alignment, Side } from "driver.js";

/** One step of a tour: the element it points at and what it says about it. */
export interface TourStep {
  /** The `data-tour` value of the element; without one, the step is shown in the middle of the page. */
  target?: string;
  /** Translation key of the title. */
  title: string;
  /** Translation key of the text. */
  description: string;
  side?: Side;
  align?: Alignment;
}

/**
 * A guided tour of one page. Raise `version` when the tour changes enough that users who completed
 * it should see it again.
 */
export interface Tour {
  id: string;
  version: number;
  steps: TourStep[];
}
