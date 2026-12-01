/**
 * A copy of `obj` without the own properties `predicate` says to drop; `null` and `undefined` give
 * an empty object. For the property bags of features, where `undefined` and `""` mean "not set".
 */
export function omitBy<T extends object>(
  obj: T | null | undefined,
  predicate: (value: unknown, key: string) => boolean,
): Partial<T> {
  return Object.fromEntries(
    Object.entries(obj ?? {}).filter(([key, value]) => !predicate(value, key)),
  ) as Partial<T>;
}
