import { useBooleanFlagValue } from "@openfeature/react-sdk";
import { act, fireEvent, render, screen } from "@testing-library/react";
import type { ApiError } from "api/errors";
import { errorResult, loadingResult, readyResult } from "api/testing/results";
import { useContext } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { startTour } from "./startTour";
import type { Tour } from "./tour";
import { TourContext, TourProvider, useTour } from "./TourContext";

const useTourCompletions = vi.hoisted(() => vi.fn());
const record = vi.hoisted(() => vi.fn());
vi.mock("api", () => ({
  useTourCompletions,
  useRecordTourCompletion: () => [record, { loading: false, error: undefined }],
}));
vi.mock("@openfeature/react-sdk", () => ({ useBooleanFlagValue: vi.fn() }));
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
vi.mock("./startTour", () => ({ startTour: vi.fn() }));

const destroy = vi.fn();

const tour: Tour = {
  id: "incident-list",
  version: 2,
  steps: [{ title: "welcome.title", description: "welcome.text" }],
};

const completed = (version: number) =>
  readyResult({
    completions: [{ tourId: "incident-list", version, completedAt: new Date() }],
  });

function Page() {
  useTour(tour);
  return null;
}

function HelpButton() {
  const { tour: current, start } = useContext(TourContext);
  return current ? (
    <button type="button" onClick={start}>
      help {current.id}
    </button>
  ) : (
    <p>no tour</p>
  );
}

function renderPage({ withPage = true } = {}) {
  const view = (page: boolean) => (
    <TourProvider>
      {page && <Page />}
      <HelpButton />
    </TourProvider>
  );
  const result = render(view(withPage));
  return { ...result, showPage: (page: boolean) => result.rerender(view(page)) };
}

/** The `onEnd` callback of the n-th started tour. */
function onEnd(n = 0): () => void {
  return vi.mocked(startTour).mock.calls[n]![2];
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(useBooleanFlagValue).mockReturnValue(true);
  vi.mocked(startTour).mockReturnValue({ destroy } as never);
  useTourCompletions.mockReturnValue(readyResult({ completions: [] }));
  record.mockResolvedValue(undefined);
});

describe("TourProvider", () => {
  it("starts a tour the user has never completed", () => {
    renderPage();

    expect(startTour).toHaveBeenCalledTimes(1);
    expect(vi.mocked(startTour).mock.calls[0]![0]).toBe(tour);
  });

  it("starts a tour again when its version is newer than the completed one", () => {
    useTourCompletions.mockReturnValue(completed(1));

    renderPage();

    expect(startTour).toHaveBeenCalledTimes(1);
  });

  it("does not start a tour completed in its current version", () => {
    useTourCompletions.mockReturnValue(completed(2));

    renderPage();

    expect(startTour).not.toHaveBeenCalled();
  });

  it("does not start a tour while the completions load or when they failed", () => {
    useTourCompletions.mockReturnValue(loadingResult());
    const { rerender } = render(
      <TourProvider>
        <Page />
      </TourProvider>,
    );
    useTourCompletions.mockReturnValue(errorResult({ code: "INTERNAL_ERROR" } as ApiError));
    rerender(
      <TourProvider>
        <Page />
      </TourProvider>,
    );

    expect(startTour).not.toHaveBeenCalled();
  });

  it("starts a tour again when the user comes back to a page left during the tour", () => {
    const { showPage } = renderPage();

    showPage(false);
    showPage(true);

    expect(startTour).toHaveBeenCalledTimes(2);
  });

  it("does not start a tour again in this tab once the user ended it", () => {
    const { showPage } = renderPage();

    act(() => onEnd()());
    showPage(false);
    showPage(true);

    expect(startTour).toHaveBeenCalledTimes(1);
  });

  it("offers no tour and fetches nothing without the flag", () => {
    vi.mocked(useBooleanFlagValue).mockReturnValue(false);

    renderPage();

    expect(screen.getByText("no tour")).toBeInTheDocument();
    expect(useTourCompletions).not.toHaveBeenCalled();
    expect(startTour).not.toHaveBeenCalled();
  });

  it("offers no tour on a page without one", () => {
    renderPage({ withPage: false });

    expect(screen.getByText("no tour")).toBeInTheDocument();
    expect(useTourCompletions).not.toHaveBeenCalled();
  });

  it("records the tour's version as completed when the user ends it", () => {
    renderPage();

    act(() => onEnd()());

    expect(record).toHaveBeenCalledWith({ tourId: "incident-list", version: 2 });
  });

  it("restarts the current tour on request, ending the one that runs", () => {
    useTourCompletions.mockReturnValue(completed(2));
    renderPage();

    fireEvent.click(screen.getByText("help incident-list"));
    fireEvent.click(screen.getByText("help incident-list"));

    expect(startTour).toHaveBeenCalledTimes(2);
    expect(destroy).toHaveBeenCalledTimes(1);
  });

  it("ends the running tour without recording it when the page goes away", () => {
    const { showPage } = renderPage();

    showPage(false);

    expect(destroy).toHaveBeenCalledTimes(1);
    expect(record).not.toHaveBeenCalled();
    expect(screen.getByText("no tour")).toBeInTheDocument();
  });

  it("ends the running tour without recording it when the flag is turned off", () => {
    const { showPage } = renderPage();

    vi.mocked(useBooleanFlagValue).mockReturnValue(false);
    showPage(true);

    expect(destroy).toHaveBeenCalledTimes(1);
    expect(record).not.toHaveBeenCalled();
    expect(screen.getByText("no tour")).toBeInTheDocument();
  });

  it("does not restart a tour started by hand when the completions arrive", () => {
    useTourCompletions.mockReturnValue(loadingResult());
    const { showPage } = renderPage();
    fireEvent.click(screen.getByText("help incident-list"));

    useTourCompletions.mockReturnValue(readyResult({ completions: [] }));
    showPage(true);

    expect(startTour).toHaveBeenCalledTimes(1);
    expect(destroy).not.toHaveBeenCalled();
  });

  it("ignores a failure to store the completion", async () => {
    record.mockRejectedValue(new Error("offline"));
    renderPage();

    // A rejection that is not caught fails the test run.
    await act(async () => onEnd()());

    expect(record).toHaveBeenCalledTimes(1);
  });
});
