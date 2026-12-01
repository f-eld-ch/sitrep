import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { TODAY_CHECK_INTERVAL_MS, useToday } from "./useToday";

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
    const first = result.current;
    const rendersBefore = renders;

    act(() => {
      vi.advanceTimersByTime(TODAY_CHECK_INTERVAL_MS * 3);
    });

    expect(result.current).toBe(first);
    expect(renders).toBe(rendersBefore);
  });

  it("moves on to the next day at the first check after midnight", () => {
    vi.setSystemTime(new Date(2026, 11, 1, 23, 55));

    const { result } = renderHook(() => useToday());
    expect(result.current).toBe(new Date(2026, 11, 1).getTime());

    act(() => {
      vi.advanceTimersByTime(TODAY_CHECK_INTERVAL_MS);
    });

    expect(result.current).toBe(new Date(2026, 11, 2).getTime());
  });

  it("stops checking after unmount", () => {
    const { unmount } = renderHook(() => useToday());

    unmount();

    expect(vi.getTimerCount()).toBe(0);
  });
});
