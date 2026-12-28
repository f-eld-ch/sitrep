import { describe, expect, it } from "vitest";
import { toTourCompletion } from "./mapper";

describe("toTourCompletion", () => {
  it("maps every field and turns the completion time into a Date", () => {
    expect(
      toTourCompletion({
        tourId: "incident-list",
        version: 2,
        completedAt: "2026-12-01T10:00:00Z",
      }),
    ).toEqual({
      tourId: "incident-list",
      version: 2,
      completedAt: new Date("2026-12-01T10:00:00Z"),
    });
  });
});
