import { describe, expect, it } from "vitest";
import { de } from "../../i18n/locales";
import { incidentListTour } from "./tour";

/** The text at a dotted translation key, or undefined when there is none. */
function lookup(key: string): unknown {
  return key
    .split(".")
    .reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], de);
}

describe("incident list tour", () => {
  // The other locales are checked against German in i18n/index.test.ts.
  it.each(incidentListTour.steps.flatMap((step) => [step.title, step.description]))(
    "has a German text for %s",
    (key) => {
      expect(lookup(key)).toEqual(expect.any(String));
    },
  );
});
