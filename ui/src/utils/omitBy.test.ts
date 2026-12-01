import { describe, expect, it } from "vitest";
import { omitBy } from "./omitBy";

describe("omitBy", () => {
  it("drops the properties the predicate picks and keeps the rest", () => {
    expect(
      omitBy({ a: 1, b: undefined, c: "", d: 0, e: null }, (v) => v === undefined || v === ""),
    ).toEqual({
      a: 1,
      d: 0,
      e: null,
    });
  });

  it("hands the key to the predicate", () => {
    expect(omitBy({ keep: 1, drop: 2 }, (_v, key) => key === "drop")).toEqual({ keep: 1 });
  });

  it("returns a new object and leaves the original alone", () => {
    const original = { a: 1, b: undefined };

    const result = omitBy(original, (v) => v === undefined);

    expect(result).not.toBe(original);
    expect(original).toEqual({ a: 1, b: undefined });
  });

  it.each([null, undefined])("gives an empty object for %s", (value) => {
    expect(omitBy(value, () => true)).toEqual({});
  });

  it("ignores inherited properties", () => {
    const proto = { inherited: 1 };
    const obj = Object.assign(Object.create(proto), { own: 2 });

    expect(omitBy(obj, () => false)).toEqual({ own: 2 });
  });
});
