import { useApolloClient, useQuery } from "@apollo/client/react";
import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { GET_INCIDENTS } from "../incident/documents";
import { useImportStatus } from "./queries";

vi.mock("@apollo/client/react", () => ({ useQuery: vi.fn(), useApolloClient: vi.fn() }));

const refetchQueries = vi.fn();
const stopPolling = vi.fn();
const startPolling = vi.fn();

function mockState(state: string, refetch: () => Promise<unknown> = () => Promise.resolve()) {
  vi.mocked(useQuery).mockReturnValue({
    loading: false,
    refetch,
    startPolling,
    stopPolling,
    data: {
      incidentImportStatus: {
        id: "imp-1",
        state,
        uploadedBytes: 1,
        processedEvents: 0,
        totalEvents: 0,
        incidentId: null,
        finalized: false,
        warnings: [],
        errorCode: null,
        errorMessage: null,
        preview: null,
      },
    },
  } as never);
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(useApolloClient).mockReturnValue({ refetchQueries } as never);
});

describe("useImportStatus", () => {
  it("fetches the incident list again once a running import is done", () => {
    mockState("PROJECTING");
    const { rerender } = renderHook(() => useImportStatus("imp-1", true));
    expect(refetchQueries).not.toHaveBeenCalled();

    mockState("DONE");
    rerender();

    expect(refetchQueries).toHaveBeenCalledWith({ include: [GET_INCIDENTS] });
  });

  it("stops polling as soon as the import is no longer working", () => {
    mockState("IMPORTING");
    const { rerender } = renderHook(() => useImportStatus("imp-1", true));
    expect(stopPolling).not.toHaveBeenCalled();

    mockState("FAILED");
    rerender();

    expect(stopPolling).toHaveBeenCalled();
    expect(refetchQueries).not.toHaveBeenCalled();
  });

  it("leaves the list alone for an import that was never seen working", () => {
    mockState("DONE");
    renderHook(() => useImportStatus("imp-1", false));

    expect(refetchQueries).not.toHaveBeenCalled();
  });

  it("starts polling again when the same import is confirmed again, and hides the old failure until a fresh answer", async () => {
    let answer: () => void = () => {};
    const refetch = vi.fn(() => new Promise<void>((resolve) => (answer = resolve)));

    mockState("FAILED", refetch);
    const { result, rerender } = renderHook(({ key }) => useImportStatus("imp-1", true, key), {
      initialProps: { key: 1 },
    });
    // The first confirm: nothing is stale yet once its answer is in.
    await act(async () => answer());

    // The import failed; polling was stopped, and the person continues it.
    rerender({ key: 2 });

    expect(startPolling).toHaveBeenLastCalledWith(1000);
    expect(refetch).toHaveBeenCalled();
    // The failure of the first run is not shown for the second.
    expect(result.current.status).toBe("loading");

    mockState("IMPORTING", refetch);
    await act(async () => answer());
    rerender({ key: 2 });

    expect(result.current.status).toBe("ready");
    expect(result.current.data?.import.state).toBe("IMPORTING");
  });

  it("does not start anything extra before the first confirm", () => {
    mockState("UPLOADED");
    renderHook(() => useImportStatus("imp-1", false, 0));

    expect(startPolling).not.toHaveBeenCalled();
  });
});
