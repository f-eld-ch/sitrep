/** Anything JSON can hold. */
export type Json = null | boolean | number | string | Json[] | { [key: string]: Json };

export type Layer = {
  id: string;
  source?: string;
  layout?: Record<string, Json>;
  paint?: Record<string, Json>;
} & Record<string, Json | undefined>;

/** A style as plain JSON, which is all this needs of it. */
export interface StyleJson {
  name?: string;
  glyphs?: string;
  sprite?: Json;
  sources: Record<string, { [key: string]: Json }>;
  layers: Layer[];
  [key: string]: Json | Layer[] | Record<string, { [key: string]: Json }> | undefined;
}

/** What is changed on one layer of the upstream style. */
export interface LayerOverride {
  /**
   * Properties set to a value, by path (`paint.line-color`, `layout.icon-image`, `filter`,
   * `minzoom`). `null` removes the property.
   */
  set?: Record<string, Json>;
  /**
   * Values replaced inside a property, by path: every value equal to `from` becomes `to`, wherever
   * it is in the expression. It is an error when `from` is not in there, so that an override that
   * upstream has made obsolete is noticed, not left behind.
   */
  replace?: Record<string, [from: Json, to: Json][]>;
}

export interface AddedLayer {
  /** The id of the layer it comes after or before. */
  after?: string;
  before?: string;
  layer: Layer;
}

export interface FontConfig {
  /** Upstream font stack to ours. A font of the style that is not in here is an error. */
  map: Record<string, string>;
  /** Layers whose fonts are all replaced by one of ours, where the table does not fit. */
  layers?: Record<string, string>;
}

export interface StyleConfig {
  /** The file in `src/assets/map/styles`. */
  output: string;
  /** The name of the style at swisstopo. */
  upstream: string;
  /** Where our sprite of this style is served, without `.json` and `@2x.png`. */
  sprite: string;
  /** Sources that are called something else here (`relief_v1.0.0` is `terrain_v1.0.0`). */
  sourceRenames?: Record<string, string>;
  removeLayers?: string[];
  layers?: Record<string, LayerOverride>;
  addLayers?: AddedLayer[];
  fonts: FontConfig;
}

export interface Config {
  /** The version of the styles at swisstopo, as it is in the URL. */
  upstreamVersion: string;
  /** Where swisstopo serves the glyphs and tiles, and where we serve them from instead. */
  glyphs: string;
  tiles: { from: string; to: string };
  fonts: { allowed: string[] };
  styles: Record<string, StyleConfig>;
}

const clone = <T>(value: T): T => JSON.parse(JSON.stringify(value)) as T;
const same = (a: Json | undefined, b: Json | undefined): boolean =>
  JSON.stringify(a) === JSON.stringify(b);

/** A value that is not a leaf: an array or an object. */
const isContainer = (value: Json | undefined): value is Json[] | { [key: string]: Json } =>
  typeof value === "object" && value !== null;

/** Every string in a value, however deep. */
export function strings(value: Json | undefined, found: string[] = []): string[] {
  if (typeof value === "string") found.push(value);
  else if (Array.isArray(value)) for (const item of value) strings(item, found);
  else if (isContainer(value)) for (const item of Object.values(value)) strings(item, found);

  return found;
}

const EXPRESSION_OPERATORS = new Set([
  "match",
  "case",
  "step",
  "coalesce",
  "literal",
  "get",
  "let",
  "var",
  "concat",
]);

/**
 * The font stacks a `text-font` can come out as: the names of a plain list, or in the lists of
 * `literal` inside an expression. The other strings of an expression (what `match` looks at and
 * compares with) are not fonts.
 */
export function fontNames(value: Json | undefined): string[] {
  if (!Array.isArray(value)) return [];
  if (value[0] === "literal") return strings(value[1]);
  if (typeof value[0] === "string" && EXPRESSION_OPERATORS.has(value[0])) {
    return value.slice(1).flatMap((item) => fontNames(item));
  }

  return strings(value);
}

/** `value` with every part equal to `from` replaced by `to`, and how many there were. */
export function replaceIn(value: Json, from: Json, to: Json): { value: Json; count: number } {
  if (same(value, from)) return { value: clone(to), count: 1 };
  if (Array.isArray(value)) {
    let count = 0;
    const items = value.map((item) => {
      const result = replaceIn(item, from, to);
      count += result.count;
      return result.value;
    });

    return { value: items, count };
  }
  if (isContainer(value)) {
    let count = 0;
    const entries = Object.entries(value).map(([key, item]) => {
      const result = replaceIn(item, from, to);
      count += result.count;
      return [key, result.value] as const;
    });

    return { value: Object.fromEntries(entries), count };
  }

  return { value, count: 0 };
}

/** The property at a path such as `paint.line-color` or `filter`. */
function read(layer: Layer, path: string): Json | undefined {
  const [group, name] = path.split(".");

  return name === undefined
    ? layer[group]
    : (layer[group] as Record<string, Json> | undefined)?.[name];
}

function write(layer: Layer, path: string, value: Json): void {
  const [group, name] = path.split(".");
  if (name === undefined) {
    if (value === null) delete layer[group];
    else layer[group] = value;

    return;
  }

  const holder = ((layer[group] as Record<string, Json> | undefined) ??= {});
  if (value === null) delete holder[name];
  else holder[name] = value;
  // `paint` and `layout` are left out when they would be empty.
  if (Object.keys(holder).length === 0) delete layer[group];
}

/** Replaces every font of the stack, whether it is a plain list or inside an expression. */
function mapFonts(layer: Layer, font: FontConfig, problems: string[]): void {
  const value = layer.layout?.["text-font"];
  if (value === undefined) return;

  const forced = font.layers?.[layer.id];
  let result: Json = value;
  for (const upstream of new Set(strings(value))) {
    // Only names of fonts are looked at: an expression holds other strings, too.
    if (!/Frutiger|B612/.test(upstream)) continue;

    const ours =
      forced ?? font.map[upstream] ?? (upstream.startsWith("B612") ? upstream : undefined);
    if (ours === undefined) {
      problems.push(`layer ${layer.id}: no B612 font for "${upstream}"`);
      continue;
    }
    result = replaceIn(result, upstream, ours).value;
  }
  layer.layout!["text-font"] = result;
}

/**
 * Turns an upstream style of swisstopo into ours: our tiles, glyphs and sprite, B612 for all text,
 * and our changes to single layers.
 *
 * Everything the configuration names has to be in the upstream style. A layer that was renamed or
 * dropped is an error, not a silently skipped change, so the next update shows what to look at.
 */
export function transformStyle(upstream: StyleJson, style: StyleConfig, config: Config): StyleJson {
  const result = clone(upstream);
  const problems: string[] = [];
  const warnings: string[] = [];

  result.glyphs = config.glyphs;
  result.sprite = [{ id: "default", url: style.sprite }];

  // Sources: our tiles, and the names we give them.
  const sources: StyleJson["sources"] = {};
  for (const [name, source] of Object.entries(result.sources)) {
    const ours = style.sourceRenames?.[name] ?? name;
    const next = clone(source);
    if (typeof next.url === "string") {
      next.url = next.url.startsWith(config.tiles.from)
        ? config.tiles.to + next.url.slice(config.tiles.from.length)
        : next.url;
    }
    sources[ours] = next;
  }
  result.sources = sources;
  for (const layer of result.layers) {
    if (layer.source !== undefined)
      layer.source = style.sourceRenames?.[layer.source] ?? layer.source;
  }

  // Layers we do not want.
  for (const id of style.removeLayers ?? []) {
    if (!result.layers.some((layer) => layer.id === id)) {
      warnings.push(`layer ${id} is not in the upstream style, so there is nothing to remove`);
    }
  }
  const removed = new Set(style.removeLayers ?? []);
  result.layers = result.layers.filter((layer) => !removed.has(layer.id));

  // Our changes to layers.
  for (const [id, override] of Object.entries(style.layers ?? {})) {
    const layer = result.layers.find((candidate) => candidate.id === id);
    if (!layer) {
      problems.push(`layer ${id} is not in the upstream style: renamed or dropped? (layers)`);
      continue;
    }
    for (const [path, value] of Object.entries(override.set ?? {}))
      write(layer, path, clone(value));
    for (const [path, pairs] of Object.entries(override.replace ?? {})) {
      for (const [from, to] of pairs) {
        const current = read(layer, path);
        const done =
          current === undefined ? { value: null, count: 0 } : replaceIn(current, from, to);
        if (done.count === 0) {
          problems.push(`layer ${id} ${path}: ${JSON.stringify(from)} is not in there any more`);
        } else {
          write(layer, path, done.value);
        }
      }
    }
  }

  // Fonts, after the changes above, which may bring fonts of their own.
  for (const layer of result.layers) mapFonts(layer, style.fonts, problems);
  for (const id of Object.keys(style.fonts.layers ?? {})) {
    if (!result.layers.some((layer) => layer.id === id)) {
      problems.push(`layer ${id} is not in the upstream style: renamed or dropped? (fonts.layers)`);
    }
  }

  // Layers of ours.
  for (const { after, before, layer } of style.addLayers ?? []) {
    const anchor = after ?? before;
    const at = result.layers.findIndex((candidate) => candidate.id === anchor);
    if (at === -1) {
      problems.push(
        `layer ${layer.id} goes ${after ? "after" : "before"} ${anchor}, which is not in the style`,
      );
      continue;
    }
    if (result.layers.some((candidate) => candidate.id === layer.id)) {
      problems.push(
        `layer ${layer.id} is in the upstream style now: is ours still needed? (addLayers)`,
      );
      continue;
    }
    result.layers.splice(after ? at + 1 : at, 0, clone(layer));
  }

  // What must hold for the result.
  const allowed = new Set(config.fonts.allowed);
  for (const layer of result.layers) {
    for (const font of fontNames(layer.layout?.["text-font"])) {
      if (!allowed.has(font)) problems.push(`layer ${layer.id}: font "${font}" is not one of ours`);
    }
  }
  const ids = result.layers.map((layer) => layer.id);
  for (const id of new Set(ids.filter((id, index) => ids.indexOf(id) !== index))) {
    problems.push(`layer id ${id} is used twice`);
  }

  for (const warning of warnings) console.warn(`warning: ${warning}`);
  if (problems.length > 0) {
    throw new Error(`${style.output}:\n  ${problems.join("\n  ")}`);
  }

  return result;
}
