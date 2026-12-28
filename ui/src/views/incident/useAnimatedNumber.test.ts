import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useAnimatedNumber, useCreep } from "./useAnimatedNumber";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("useAnimatedNumber", () => {
  it("starts at the target", () => {
    const { result } = renderHook(() => useAnimatedNumber(40));

    expect(result.current).toBe(40);
  });

  it("eases to a new target instead of jumping, and ends exactly on it", () => {
    const { result, rerender } = renderHook(
      ({ target }) => useAnimatedNumber(target, { baseMs: 1000, msPerPoint: 0 }),
      {
        initialProps: { target: 0 },
      },
    );

    rerender({ target: 85 });
    expect(result.current).toBeLessThan(85);

    act(() => void vi.advanceTimersByTime(300));
    const early = result.current;
    expect(early).toBeGreaterThan(0);
    expect(early).toBeLessThan(85);

    act(() => void vi.advanceTimersByTime(300));
    expect(result.current).toBeGreaterThan(early);

    act(() => void vi.advanceTimersByTime(1000));
    expect(result.current).toBe(85);
  });

  it("starts the next move from where it is, not from the old target", () => {
    const { result, rerender } = renderHook(
      ({ target }) => useAnimatedNumber(target, { baseMs: 1000, msPerPoint: 0 }),
      {
        initialProps: { target: 0 },
      },
    );

    rerender({ target: 80 });
    act(() => void vi.advanceTimersByTime(400));
    const midway = result.current;

    rerender({ target: 10 });
    act(() => void vi.advanceTimersByTime(16));

    expect(Math.abs(result.current - midway)).toBeLessThan(5);
  });

  it("takes longer for a longer way", () => {
    const { result, rerender } = renderHook(
      ({ target }) => useAnimatedNumber(target, { baseMs: 0, msPerPoint: 100 }),
      {
        initialProps: { target: 0 },
      },
    );

    // 80 points at 100 ms each: eight seconds, not one.
    rerender({ target: 80 });
    act(() => void vi.advanceTimersByTime(2000));
    expect(result.current).toBeLessThan(80);
    expect(result.current).toBeGreaterThan(20);

    act(() => void vi.advanceTimersByTime(7000));
    expect(result.current).toBe(80);
  });

  it("does not animate for someone who asked for less motion", () => {
    vi.stubGlobal("matchMedia", () => ({ matches: true }));

    const { result, rerender } = renderHook(({ target }) => useAnimatedNumber(target), {
      initialProps: { target: 0 },
    });

    rerender({ target: 85 });
    expect(result.current).toBe(85);

    vi.unstubAllGlobals();
  });
});

describe("useCreep", () => {
  it("is the starting point while nothing is happening", () => {
    const { result } = renderHook(() => useCreep(85, 99, false));

    expect(result.current).toBe(85);
  });

  it("moves on by about a point a second until it reaches the ceiling, then holds", () => {
    const { result } = renderHook(() => useCreep(85, 99, true));

    act(() => void vi.advanceTimersByTime(4000));
    expect(result.current).toBeCloseTo(89, 0);

    act(() => void vi.advanceTimersByTime(6000));
    expect(result.current).toBeCloseTo(95, 0);

    act(() => void vi.advanceTimersByTime(60000));
    expect(result.current).toBe(99);
  });

  it("follows a changed starting point", () => {
    const { result, rerender } = renderHook(({ from }) => useCreep(from, 99, true), {
      initialProps: { from: 80 },
    });

    act(() => void vi.advanceTimersByTime(2000));
    rerender({ from: 85 });

    expect(result.current).toBeGreaterThanOrEqual(85);
  });

  it("goes back to the starting point when it stops", () => {
    const { result, rerender } = renderHook(({ active }) => useCreep(85, 99, active), {
      initialProps: { active: true },
    });

    act(() => void vi.advanceTimersByTime(5000));
    expect(result.current).toBeGreaterThan(85);

    rerender({ active: false });
    expect(result.current).toBe(85);
  });
});
