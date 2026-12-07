import { renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { ApiError } from "../errors";
import { graphQlError, mockMutation, mutateOptions, newCache } from "../testing/mutations";
import { useRecordTourCompletion } from "./commands";
import { LIST_TOUR_COMPLETIONS } from "./documents";

vi.mock("@apollo/client/react", () => ({ useMutation: vi.fn() }));

const completion = (tourId: string, version: number, completedAt = "2026-12-01T10:00:00Z") => ({
  __typename: "TourCompletion" as const,
  tourId,
  version,
  completedAt,
});

describe("useRecordTourCompletion", () => {
  const stored = completion("incident-list", 2);

  it("sends the tour and version and returns the completion as stored", async () => {
    const mutate = await mockMutation({ resolved: { data: { recordTourCompletion: stored } } });
    const { result } = renderHook(() => useRecordTourCompletion());

    await expect(result.current[0]({ tourId: "incident-list", version: 2 })).resolves.toEqual({
      tourId: "incident-list",
      version: 2,
      completedAt: new Date("2026-12-01T10:00:00Z"),
    });
    expect(mutateOptions(mutate).variables).toEqual({ tourId: "incident-list", version: 2 });
  });

  it("puts the stored completion into the cached list in place of the tour's previous one", async () => {
    const mutate = await mockMutation({ resolved: { data: { recordTourCompletion: stored } } });
    const { result } = renderHook(() => useRecordTourCompletion());
    await result.current[0]({ tourId: "incident-list", version: 2 });
    const cache = newCache();
    const other = completion("incident-map", 1);
    cache.writeQuery({
      query: LIST_TOUR_COMPLETIONS,
      data: { tourCompletions: [completion("incident-list", 1), other] },
    });

    mutateOptions(mutate).update?.(cache, { data: { recordTourCompletion: stored } });

    expect(cache.readQuery({ query: LIST_TOUR_COMPLETIONS })?.tourCompletions).toEqual([
      other,
      stored,
    ]);
  });

  it("leaves the cache alone while the list was never fetched", async () => {
    const mutate = await mockMutation({ resolved: { data: { recordTourCompletion: stored } } });
    const { result } = renderHook(() => useRecordTourCompletion());
    await result.current[0]({ tourId: "incident-list", version: 2 });
    const cache = newCache();

    mutateOptions(mutate).update?.(cache, { data: { recordTourCompletion: stored } });

    expect(cache.readQuery({ query: LIST_TOUR_COMPLETIONS })).toBeNull();
  });

  it("converts a failed mutation to an ApiError", async () => {
    await mockMutation({ rejection: graphQlError("INVALID_INPUT") });
    const { result } = renderHook(() => useRecordTourCompletion());

    await expect(result.current[0]({ tourId: "", version: 1 })).rejects.toMatchObject({
      code: "INVALID_INPUT",
    });
  });

  it("fails with UNKNOWN when the response carries no data", async () => {
    await mockMutation({ resolved: { data: undefined } });
    const { result } = renderHook(() => useRecordTourCompletion());

    const failure = result.current[0]({ tourId: "incident-list", version: 2 });

    await expect(failure).rejects.toBeInstanceOf(ApiError);
    await expect(failure).rejects.toMatchObject({ code: "UNKNOWN" });
  });
});
