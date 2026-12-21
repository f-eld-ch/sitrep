import { type Config, type DestroyReason, driver } from "driver.js";
import type { TFunction } from "i18next";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { startTour } from "./startTour";
import type { Tour } from "./tour";

const drive = vi.hoisted(() => vi.fn());
vi.mock("driver.js", () => ({ driver: vi.fn(() => ({ drive })) }));

const t = vi.fn((key: string) => `t(${key})`) as unknown as TFunction;

const tour: Tour = {
  id: "incident-list",
  version: 1,
  steps: [
    { title: "welcome.title", description: "welcome.text" },
    { target: "new-incident", title: "new.title", description: "new.text", side: "bottom" },
  ],
};

/** The configuration startTour handed to driver.js. */
function config(): Config {
  return vi.mocked(driver).mock.calls[0]![0]!;
}

/** Ends the tour the way driver.js does, with the given reason. */
function end(reason: DestroyReason) {
  config().onDestroyed?.(undefined, {}, { reason } as never);
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe("startTour", () => {
  it("shows the steps, translated, pointing at their data-tour elements", () => {
    startTour(tour, t, vi.fn());

    expect(config().steps).toEqual([
      {
        element: undefined,
        popover: {
          title: "t(welcome.title)",
          description: "t(welcome.text)",
          side: undefined,
          align: undefined,
        },
      },
      {
        element: '[data-tour="new-incident"]',
        popover: {
          title: "t(new.title)",
          description: "t(new.text)",
          side: "bottom",
          align: undefined,
        },
      },
    ]);
    expect(drive).toHaveBeenCalledTimes(1);
  });

  it("lets a step wait for its element while the page is still loading", () => {
    startTour(tour, t, vi.fn());

    expect(config().waitForElement).toBeGreaterThan(0);
  });

  it("labels the buttons and the progress in the user's language", () => {
    startTour(tour, t, vi.fn());

    expect(config()).toMatchObject({
      nextBtnText: "t(tour.next)",
      prevBtnText: "t(tour.previous)",
      doneBtnText: "t(tour.done)",
      closeBtnLabel: "t(tour.close)",
      showProgress: true,
      popoverClass: "sitrep-tour",
    });
    expect(t).toHaveBeenCalledWith("tour.progress", {
      current: "{{current}}",
      total: "{{total}}",
    });
  });

  it("keeps the tour open on a click beside the popover", () => {
    startTour(tour, t, vi.fn());

    expect(config().overlayClickBehavior).toBe("none");
  });

  it("keeps the highlighted element from being used during the tour", () => {
    startTour(tour, t, vi.fn());

    expect(config().disableActiveInteraction).toBe(true);
  });

  it.each<DestroyReason>(["done", "close", "escape"])(
    "reports the end when the user ends the tour (%s)",
    (reason) => {
      const onEnd = vi.fn();
      startTour(tour, t, onEnd);

      end(reason);

      expect(onEnd).toHaveBeenCalledTimes(1);
    },
  );

  it.each<DestroyReason>(["api", "replaced"])(
    "does not report the end when the app ends the tour (%s)",
    (reason) => {
      const onEnd = vi.fn();
      startTour(tour, t, onEnd);

      end(reason);

      expect(onEnd).not.toHaveBeenCalled();
    },
  );
});
