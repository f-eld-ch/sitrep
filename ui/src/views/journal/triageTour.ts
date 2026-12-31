import { type Tour, useTour } from "components/tour";

/** The tour of the triage. It needs a message that is being triaged, so its steps are shown. */
export const triageTour: Tour = {
  id: "triage",
  version: 1,
  steps: [
    {
      title: "tour.triage.welcome.title",
      description: "tour.triage.welcome.description",
    },
    {
      target: "message-stack",
      title: "tour.triage.messages.title",
      description: "tour.triage.messages.description",
      side: "right",
    },
    {
      target: "message-stack-filters",
      title: "tour.triage.filters.title",
      description: "tour.triage.filters.description",
      side: "top",
    },
    {
      target: "triage-steps",
      title: "tour.triage.steps.title",
      description: "tour.triage.steps.description",
      side: "bottom",
    },
    {
      target: "triage-actions",
      title: "tour.triage.actions.title",
      description: "tour.triage.actions.description",
      side: "top",
    },
    {
      target: "triage-keys",
      title: "tour.triage.keys.title",
      description: "tour.triage.keys.description",
      side: "bottom",
      align: "end",
    },
  ],
};

/** Makes the triage tour the tour of the page; rendered only while a message is being triaged. */
export function TriageTour() {
  useTour(triageTour);
  return null;
}
