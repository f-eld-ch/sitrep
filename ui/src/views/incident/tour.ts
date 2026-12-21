import { type Tour, useTour } from "components/tour";

/** The tour of the incident list. Its cards are the point of the page, so it needs one on screen. */
export const incidentListTour: Tour = {
  id: "incident-list",
  version: 1,
  steps: [
    {
      title: "tour.incidentList.welcome.title",
      description: "tour.incidentList.welcome.description",
    },
    {
      target: "incident-create",
      title: "tour.incidentList.create.title",
      description: "tour.incidentList.create.description",
    },
    {
      target: "incident-show-closed",
      title: "tour.incidentList.showClosed.title",
      description: "tour.incidentList.showClosed.description",
    },
    {
      target: "incident-card",
      title: "tour.incidentList.card.title",
      description: "tour.incidentList.card.description",
    },
    {
      target: "incident-actions",
      title: "tour.incidentList.actions.title",
      description: "tour.incidentList.actions.description",
    },
  ],
};

/** Makes the incident list tour the tour of the page; rendered only while a card is shown. */
export function IncidentListTour() {
  useTour(incidentListTour);
  return null;
}
