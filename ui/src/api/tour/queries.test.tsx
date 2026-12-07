import { useQuery } from "@apollo/client/react";
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { graphQlError } from "../testing/mutations";
import { LIST_TOUR_COMPLETIONS } from "./documents";
import { useTourCompletions } from "./queries";

vi.mock("@apollo/client/react", () => ({ useQuery: vi.fn() }));

const refetch = vi.fn();

function mockQuery(result: Record<string, unknown>) {
  vi.mocked(useQuery).mockReturnValue({ loading: false, refetch, ...result } as never);
}

beforeEach(() => {
  refetch.mockReset();
  vi.mocked(useQuery).mockReset();
});

const wire = {
  tourCompletions: [
    {
      __typename: "TourCompletion",
      tourId: "incident-list",
      version: 2,
      completedAt: "2026-12-01T10:00:00Z",
    },
  ],
};

const mapped = {
  completions: [
    { tourId: "incident-list", version: 2, completedAt: new Date("2026-12-01T10:00:00Z") },
  ],
};

describe("useTourCompletions", () => {
  it("is loading while the first response is pending", () => {
    mockQuery({ loading: true, data: undefined });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({
      status: "loading",
      data: undefined,
      error: undefined,
      isRefreshing: false,
    });
  });

  it("is ready with the mapped data", () => {
    mockQuery({ data: wire });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({
      status: "ready",
      data: mapped,
      error: undefined,
      isRefreshing: false,
    });
  });

  it("stays ready and marks a background refetch as refreshing", () => {
    mockQuery({ loading: true, data: wire });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({ status: "ready", data: mapped, isRefreshing: true });
  });

  it("falls back to no completions when the response carries no data", () => {
    mockQuery({ data: undefined });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({ status: "ready", data: { completions: [] } });
  });

  it("is an error with an ApiError and no data when the request failed", () => {
    mockQuery({ error: graphQlError("FORBIDDEN"), data: undefined });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({
      status: "error",
      data: undefined,
      error: { name: "ApiError", code: "FORBIDDEN" },
    });
  });

  it("keeps the stale data next to the error", () => {
    mockQuery({ error: graphQlError("INTERNAL_ERROR"), data: wire });
    const { result } = renderHook(() => useTourCompletions());

    expect(result.current).toMatchObject({
      status: "error",
      data: mapped,
      error: { code: "INTERNAL_ERROR" },
    });
  });

  it("refresh refetches the query", () => {
    mockQuery({ data: wire });
    const { result } = renderHook(() => useTourCompletions());

    result.current.refresh();

    expect(refetch).toHaveBeenCalledTimes(1);
  });

  it("does not poll", () => {
    mockQuery({ data: wire });
    renderHook(() => useTourCompletions());

    expect(useQuery).toHaveBeenCalledWith(LIST_TOUR_COMPLETIONS);
  });
});
