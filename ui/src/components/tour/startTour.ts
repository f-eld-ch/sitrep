import { type DestroyReason, type Driver, driver } from "driver.js";
import type { TFunction } from "i18next";
import type { Tour } from "./tour";
import "./Tour.css";

/** How the user ends a tour. The app ends it too ("api"), when the page goes away. */
const endedByUser: ReadonlySet<DestroyReason> = new Set(["done", "close", "escape"]);

/**
 * How long a step waits for its element, which a page that is still loading has not rendered yet.
 * After that, the step is shown in the middle of the page.
 */
const waitForElementMs = 5000;

/** Shows the tour and calls `onEnd` when the user finishes or closes it. */
export function startTour(tour: Tour, t: TFunction, onEnd: () => void): Driver {
  const tourDriver = driver({
    steps: tour.steps.map((step) => ({
      element: step.target ? `[data-tour="${step.target}"]` : undefined,
      popover: {
        title: t(step.title),
        description: t(step.description),
        side: step.side,
        align: step.align,
      },
    })),
    waitForElement: waitForElementMs,
    // A click beside the popover is easily a slip, so it does not end the tour.
    overlayClickBehavior: "none",
    // Disables active interaction, so the user cannot click the highlighted element, which may leave
    // the page during the tour.
    disableActiveInteraction: true,
    popoverClass: "sitrep-tour",
    showProgress: true,
    // driver.js fills in these placeholders itself, so they go through i18next unchanged.
    progressText: t("tour.progress", { current: "{{current}}", total: "{{total}}" }),
    nextBtnText: t("tour.next"),
    prevBtnText: t("tour.previous"),
    doneBtnText: t("tour.done"),
    closeBtnLabel: t("tour.close"),
    onDestroyed: (_element, _step, { reason }) => {
      if (reason && endedByUser.has(reason)) onEnd();
    },
  });
  tourDriver.drive();
  return tourDriver;
}
