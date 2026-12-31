import { render } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { readyResult } from "api/testing/results";
import { TourContext } from "components/tour";
import { Medium, PriorityStatus, TriageStatus, type Message } from "types";
import JournalPage from "./JournalPage";
import List from "./List";
import { journalTour } from "./tour";

vi.mock("react-i18next", () => ({
  useTranslation: () => ({ t: (key: string | string[]) => String(key), i18n: { language: "de" } }),
}));
vi.mock("react-to-print", () => ({ useReactToPrint: () => vi.fn() }));

const api = vi.hoisted(() => ({
  useIncidentMessages: vi.fn(),
  useIncidentDetails: vi.fn(),
  useHasIncidentMessages: vi.fn(),
}));
vi.mock("api", async (importOriginal) => ({ ...(await importOriginal<object>()), ...api }));

const message: Message = {
  id: "m1",
  number: 1,
  content: "Inhalt",
  sender: "Absender",
  senderDetail: "",
  receiver: "Empfänger",
  receiverDetail: "",
  time: new Date("2026-01-15T10:00:00Z"),
  createdAt: new Date("2026-01-15T10:00:00Z"),
  updatedAt: new Date("2026-01-15T10:00:00Z"),
  deletedAt: new Date(0),
  divisions: [],
  medium: Medium.Radio,
  triageId: TriageStatus.Pending,
  priorityId: PriorityStatus.Normal,
  attachments: [],
  acknowledgements: [],
  author: "",
};

function renderWithTour(page: React.ReactElement) {
  const register = vi.fn(() => vi.fn());
  render(
    <TourContext.Provider value={{ tour: null, register, start: () => {} }}>
      <MemoryRouter initialEntries={["/incident/i1/journal/messages"]}>
        <Routes>
          <Route path="/incident/:incidentId/journal/messages" element={page} />
        </Routes>
      </MemoryRouter>
    </TourContext.Provider>,
  );
  return { register };
}

describe("JournalPage tour", () => {
  beforeEach(() => {
    // The page scrolls to the newest message, which jsdom does not implement.
    vi.stubGlobal("scroll", vi.fn());
    api.useIncidentMessages.mockReturnValue(
      readyResult({ messages: [message], incidentDivisions: [] }),
    );
    api.useIncidentDetails.mockReturnValue(readyResult({ incident: { name: "Hochwasser" } }));
    api.useHasIncidentMessages.mockReturnValue(true);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("has every element its tour points at", () => {
    renderWithTour(<JournalPage />);
    const targets = journalTour.steps.flatMap((step) => (step.target ? [step.target] : []));
    const missing = targets.filter((target) => !document.querySelector(`[data-tour="${target}"]`));
    expect(missing).toEqual([]);
  });

  it("has its tour while a message is shown", () => {
    const { register } = renderWithTour(<JournalPage />);
    expect(register).toHaveBeenCalledWith(journalTour);
  });

  it("asks whether the incident of the route has messages", () => {
    renderWithTour(<JournalPage />);
    expect(api.useHasIncidentMessages).toHaveBeenCalledWith("i1");
  });

  it("has no tour without messages", () => {
    api.useIncidentMessages.mockReturnValue(readyResult({ messages: [], incidentDivisions: [] }));
    api.useHasIncidentMessages.mockReturnValue(false);
    const { register } = renderWithTour(<JournalPage />);
    expect(register).not.toHaveBeenCalled();
  });

  it("leaves the tour to the page, so the list in the editor has none", () => {
    const { register } = renderWithTour(<List showControls />);
    expect(register).not.toHaveBeenCalled();
  });
});
