import type { Json, Layer } from "./transform.ts";

/** The names an expression can evaluate to, and the expressions that read a name from the data. */
export interface Outputs {
  names: Set<string>;
  /** Expressions whose result depends on the data, such as `["concat", "box_", ["get", "length"]]`. */
  dynamic: string[];
}

/**
 * The strings an expression can come out as: a literal, a branch of `match`, `case` or `step`, or
 * a member of `coalesce`. What a `match` looks at, and what it compares with, are not outputs:
 * `["match", ["get", "class"], "orchard", "icon_orchard", ""]` is the icon `icon_orchard`, not
 * `orchard`.
 */
export function outputs(
  expression: Json,
  found: Outputs = { names: new Set(), dynamic: [] },
): Outputs {
  if (typeof expression === "string") {
    found.names.add(expression);

    return found;
  }
  if (!Array.isArray(expression)) return found;

  const [operator, ...args] = expression;
  switch (operator) {
    case "literal":
      if (typeof args[0] === "string") found.names.add(args[0]);
      break;
    case "match": {
      // input, then label and output pairs, then the fallback
      const branches = args.slice(1);
      for (let i = 1; i < branches.length - 1; i += 2) outputs(branches[i], found);
      outputs(branches[branches.length - 1], found);
      break;
    }
    case "case":
      for (let i = 1; i < args.length - 1; i += 2) outputs(args[i], found);
      outputs(args[args.length - 1], found);
      break;
    case "step":
      outputs(args[1], found);
      for (let i = 3; i < args.length; i += 2) outputs(args[i], found);
      break;
    case "coalesce":
      for (const arg of args) outputs(arg, found);
      break;
    case "get":
    case "concat":
    case "to-string":
    case "format":
    case "image":
      found.dynamic.push(JSON.stringify(expression));
      break;
    default:
      break;
  }

  return found;
}

const IMAGE_PROPERTIES: [property: string, group: "layout" | "paint"][] = [
  ["icon-image", "layout"],
  ["fill-pattern", "paint"],
  ["line-pattern", "paint"],
  ["background-pattern", "paint"],
];

/** The images the layers of a style draw: by name, and the expressions that make a name of data. */
export function imagesOf(layers: Layer[]): { layer: string; names: string[]; dynamic: string[] }[] {
  const images: { layer: string; names: string[]; dynamic: string[] }[] = [];
  for (const layer of layers) {
    for (const [property, group] of IMAGE_PROPERTIES) {
      const value = layer[group]?.[property];
      if (value === undefined) continue;

      // A plain string can hold a field of the data in braces, "{class}".
      if (typeof value === "string") {
        const readsData = /\{[^}]+\}/.test(value);
        images.push({
          layer: layer.id,
          names: readsData ? [] : [value],
          dynamic: readsData ? [value] : [],
        });
        continue;
      }

      const found = outputs(value);
      images.push({ layer: layer.id, names: [...found.names], dynamic: found.dynamic });
    }
  }

  return images;
}
