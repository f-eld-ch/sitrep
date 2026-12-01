import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { MIDNIGHT_SLACK_MS, useToday } from "./useToday";

const HOUR_MS = 60 * 60 * 1000;

describe("useToday", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("returns the start of the current day", () => {
    vi.setSystemTime(new Date(2026, 11, 1, 14, 30));

    const { result } = renderHook(() => useToday());

    expect(result.current).toBe(new Date(2026, 11, 1).getTime());
  });

  it("keeps the same value, without re-rendering, while the day stays the same", () => {
    vi.setSystemTime(new Date(2026, 11, 1, 14, 30));
    let renders = 0;

    const { result } = renderHook(() => {
      renders++;
      return useToday();
    });
    const rendersBefore = renders;

    act(() => {
      vi.advanceTimersByTime(8 * HOUR_MS);
    });

    expect(result.current).toBe(new Date(2026, 11, 1).getTime());
    expect(renders).toBe(rendersBefore);
  });

  it("moves on to the next day just after midnight, with the slack", () => {
    vi.setSystemTime(new Date(2026, 11, 1, 23, 59, 59));

    const { result } = renderHook(() => useToday());

    // Midnight is 1s away; the day only changes once the slack has passed as well.
    act(() => {
      vi.advanceTimersByTime(1000 + MIDNIGHT_SLACK_MS - 1);
    });
    expect(result.current).toBe(new Date(2026, 11, 1).getTime());

    act(() => {
      vi.advanceTimersByTime(1);
    });
    expect(result.current).toBe(new Date(2026, 11, 2).getTime());
  });

  it("keeps rolling over on the following days", () => {
    vi.setSystemTime(new Date(2026, 11, 1, 12, 0));

    const { result } = renderHook(() => useToday());

    act(() => {
      vi.advanceTimersByTime(36 * HOUR_MS);
    });
    expect(result.current).toBe(new Date(2026, 11, 2).getTime());

    act(() => {
      vi.advanceTimersByTime(24 * HOUR_MS);
    });
    expect(result.current).toBe(new Date(2026, 11, 3).getTime());
  });

  it("stops the timer after unmount", () => {
    const { unmount } = renderHook(() => useToday());

    unmount();

    expect(vi.getTimerCount()).toBe(0);
  });
});
