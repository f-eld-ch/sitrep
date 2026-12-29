import { type Tour, useTour } from "components/tour";

/** The tour of the journal. Its messages are the point of the page, so it needs one on screen. */
export const journalTour: Tour = {
  id: "journal",
  version: 1,
  steps: [
    {
      title: "tour.journal.welcome.title",
      description: "tour.journal.welcome.description",
    },
    {
      target: "journal-filters",
      title: "tour.journal.filters.title",
      description: "tour.journal.filters.description",
    },
    {
      target: "journal-message",
      title: "tour.journal.message.title",
      description: "tour.journal.message.description",
    },
  ],
};

/** Makes the journal tour the tour of the page; rendered only while a message is shown. */
export function JournalTour() {
  useTour(journalTour);
  return null;
}
