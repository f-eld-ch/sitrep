import { type Tour, useTour } from "components/tour";

/** The tour of the journal editor. It needs the form, so an open incident. */
export const editorTour: Tour = {
  id: "journal-editor",
  version: 1,
  steps: [
    {
      title: "tour.editor.welcome.title",
      description: "tour.editor.welcome.description",
    },
    {
      target: "editor-medium",
      title: "tour.editor.medium.title",
      description: "tour.editor.medium.description",
    },
    {
      target: "editor-form",
      title: "tour.editor.form.title",
      description: "tour.editor.form.description",
    },
    {
      target: "journal-filters",
      title: "tour.editor.messages.title",
      description: "tour.editor.messages.description",
    },
  ],
};

/** Makes the editor tour the tour of the page. */
export function EditorTour() {
  useTour(editorTour);
  return null;
}
