import { useHasIncidentMessages } from "api";
import { useParams } from "react-router";
import List from "./List";
import { JournalTour } from "./tour";

/** The journal page: the messages of the incident, with the page's tour while there is one. */
export default function JournalPage() {
  const { incidentId } = useParams();
  const hasMessages = useHasIncidentMessages(incidentId ?? "");

  return (
    <>
      {hasMessages && <JournalTour />}
      <List showControls={false} autoScroll={true} />
    </>
  );
}
