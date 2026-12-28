import { type Tour, useTour } from "components/tour";

/**
 * The tour of an incident's dashboard. The figures are hidden while nothing is recorded; their step
 * is then shown in the middle of the page.
 */
export const dashboardTour: Tour = {
  id: "incident-dashboard",
  version: 1,
  steps: [
    {
      title: "tour.dashboard.welcome.title",
      description: "tour.dashboard.welcome.description",
    },
    {
      target: "dashboard-messages",
      title: "tour.dashboard.messages.title",
      description: "tour.dashboard.messages.description",
    },
    {
      target: "dashboard-map",
      title: "tour.dashboard.map.title",
      description: "tour.dashboard.map.description",
    },
    {
      target: "dashboard-timeline",
      title: "tour.dashboard.timeline.title",
      description: "tour.dashboard.timeline.description",
    },
    {
      target: "dashboard-figures",
      title: "tour.dashboard.figures.title",
      description: "tour.dashboard.figures.description",
    },
  ],
};

/** Makes the dashboard tour the tour of the page. */
export function DashboardTour() {
  useTour(dashboardTour);
  return null;
}
