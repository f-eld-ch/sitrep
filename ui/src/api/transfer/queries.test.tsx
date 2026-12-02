import { useApolloClient, useQuery } from "@apollo/client/react";
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { GET_INCIDENTS } from "../incident/documents";
import { useImportStatus } from "./queries";

vi.mock("@apollo/client/react", () => ({ useQuery: vi.fn(), useApolloClient: vi.fn() }));

const refetchQueries = vi.fn();
const stopPolling = vi.fn();

function mockState(state: string) {
  vi.mocked(useQuery).mockReturnValue({
    loading: false,
    refetch: vi.fn(),
    stopPolling,
    data: {
      incidentImportStatus: {
        id: "imp-1",
        state,
        uploadedBytes: 1,
        processedEvents: 0,
        totalEvents: 0,
        incidentId: null,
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
});
