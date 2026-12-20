import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { readyResult, loadingResult, errorResult } from "api/testing/results";
import { TourContext } from "components/tour";
import { IncidentContextProvider } from "utils";
import type { Incident } from "../../types";
import List from "./List";
import { incidentListTour } from "./tour";

const mockNavigate = vi.fn();
vi.mock("react-router", () => ({ useNavigate: () => mockNavigate }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
// The cards read the flag of the review; there is no provider in this test.
vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: () => false }));
vi.mock("dayjs", () => ({
  __esModule: true,
  default: () => ({ format: () => "formatted-date" }),
}));

const noop = vi.fn().mockResolvedValue(undefined);
const noopState = { loading: false, error: undefined };

vi.mock("components", () => ({
  Spinner: () => <div data-testid="spinner" />,
}));

vi.mock("api", () => ({
  useIncidents: vi.fn(),
  useCloseIncident: vi.fn(() => [noop, noopState]),
  useReopenIncident: vi.fn(() => [noop, noopState]),
  useDeleteIncident: vi.fn(() => [noop, noopState]),
  useMyGlobalRoles: vi.fn(() => ({ status: "ready", data: { grants: [] } })),
}));

const baseIncident: Incident = {
  id: "inc-1",
  name: "Test Incident",
  location: { id: "loc-1", name: "Sector 7", coordinates: "47,8" },
  createdAt: new Date("2024-03-15"),
  updatedAt: null,
  deletedAt: null,
  closedAt: null,
  hasReview: false,
  parentId: null,
  canWrite: true,
  canManage: true,
  canDelete: true,
  canExport: true,
  canManageAccess: true,
  accessMode: "OPEN_OPERATIONAL" as const,
  divisions: [],
  childIncidents: [],
  layers: [],
};

function renderList() {
  return render(
    <IncidentContextProvider>
      <List />
    </IncidentContextProvider>,
  );
}

describe("List (container)", () => {
  it("shows a spinner while loading", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(loadingResult());
    renderList();
    expect(screen.getByTestId("spinner")).toBeInTheDocument();
  });

  it("shows an error notification on query failure", async () => {
    const { useIncidents } = await import("api");
    const err = Object.assign(new Error("Network error"), { code: "UNKNOWN" as const });
    vi.mocked(useIncidents).mockReturnValue(errorResult(err));
    renderList();
    expect(screen.getByText("errors.UNKNOWN")).toBeInTheDocument();
  });

  it("renders incident cards when data is ready", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [baseIncident] }));
    renderList();
    expect(screen.getByText("Test Incident")).toBeInTheDocument();
  });

  it("renders no cards for an empty dataset", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [] }));
    renderList();
    expect(screen.queryByTestId("enter-button")).not.toBeInTheDocument();
  });

  it("hides closed incidents when filter is active (default)", async () => {
    const { useIncidents } = await import("api");
    const closed: Incident = {
      ...baseIncident,
      id: "inc-2",
      name: "Closed One",
      closedAt: new Date(),
    };
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [baseIncident, closed] }));
    renderList();
    expect(screen.getByText("Test Incident")).toBeInTheDocument();
    expect(screen.queryByText("Closed One")).not.toBeInTheDocument();
  });

  it("keeps a closed parent visible as context for an open child", async () => {
    const { useIncidents } = await import("api");
    const parent: Incident = {
      ...baseIncident,
      id: "parent",
      name: "Closed Regional",
      closedAt: new Date(),
    };
    const child: Incident = {
      ...baseIncident,
      id: "child",
      name: "Open Municipal",
      parentId: "parent",
    };
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [parent, child] }));
    renderList();
    expect(screen.getByText("Closed Regional")).toBeInTheDocument();
    expect(screen.getByText("Open Municipal")).toBeInTheDocument();
  });
});

describe("List tour", () => {
  const closed: Incident = { ...baseIncident, id: "inc-2", closedAt: new Date() };

  function renderWithTour() {
    const unregister = vi.fn();
    const register = vi.fn(() => unregister);
    render(
      <TourContext.Provider value={{ tour: null, register, start: () => {} }}>
        <IncidentContextProvider>
          <List />
        </IncidentContextProvider>
      </TourContext.Provider>,
    );
    return { register, unregister };
  }

  it("has every element its tour points at", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [baseIncident] }));
    renderWithTour();
    const targets = incidentListTour.steps.flatMap((step) => (step.target ? [step.target] : []));
    const missing = targets.filter((target) => !document.querySelector(`[data-tour="${target}"]`));
    expect(missing).toEqual([]);
  });

  it("has its tour while a card is shown", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [baseIncident] }));
    const { register } = renderWithTour();
    expect(register).toHaveBeenCalledWith(incidentListTour);
  });

  it.each([
    ["no incidents", []],
    ["only hidden closed ones", [closed]],
  ])("has no tour with %s", async (_, incidents) => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents }));
    const { register } = renderWithTour();
    expect(register).not.toHaveBeenCalled();
  });

  it("drops its tour when the last card is hidden", async () => {
    const { useIncidents } = await import("api");
    vi.mocked(useIncidents).mockReturnValue(readyResult({ incidents: [closed] }));
    const { register, unregister } = renderWithTour();

    fireEvent.click(screen.getByText("showClosed"));
    expect(register).toHaveBeenCalledWith(incidentListTour);

    fireEvent.click(screen.getByText("hideClosed"));
    expect(unregister).toHaveBeenCalled();
  });
});
