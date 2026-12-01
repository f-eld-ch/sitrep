import proj4 from "proj4";
import { coordinateFromString } from "utils/coordinates";

const BASE_URL = "https://api3.geo.admin.ch/rest/services/api/SearchServer";

/** The languages the search service writes its labels in. */
const SERVICE_LANGUAGES = ["de", "fr", "it", "rm", "en"];

/** A box of geographic degrees: west, south, east, north. */
export type Bounds = [west: number, south: number, east: number, north: number];

/**
 * A piece of a result's label. The service marks the kind of place in italics and the name in
 * bold, and nothing else: that is all that is carried over.
 */
export interface LabelPart {
  text: string;
  bold?: boolean;
  italic?: boolean;
}

/** One place the user can choose, in WGS84 whatever it was found by. */
export interface SearchHit {
  /** Stable and unique among the hits of one search. */
  key: string;
  label: LabelPart[];
  /** What kind of thing the service found, as it calls it ("gazetteer", "kantone", ...). */
  origin?: string;
  lon: number;
  lat: number;
  /** The extent of the place, when it has one worth framing (a lake, a municipality). */
  bounds?: Bounds;
}

/** The search service could not be asked, or did not answer with places. */
export class SearchError extends Error {}

/**
 * The parts of a label that comes with markup.
 *
 * Read by the browser's own parser into a document that is never shown, not stripped with a
 * pattern: a pattern is easily fooled by broken or nested tags ("<scr<script>ipt>"), and the
 * parser also decodes entities. Nothing in that document is run or loaded, and of its elements
 * only the emphasis survives: any other tag is dropped and its text kept. Runs of white space
 * (the service puts line breaks inside tags) become one space.
 */
export function parseLabel(label: string): LabelPart[] {
  const parts: LabelPart[] = [];

  const walk = (node: Node, bold: boolean, italic: boolean) => {
    if (node.nodeType === Node.TEXT_NODE) {
      const text = (node.textContent ?? "").replace(/\s+/g, " ");
      if (text !== "") parts.push({ text, ...(bold && { bold }), ...(italic && { italic }) });
      return;
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return;

    const tag = (node as Element).tagName.toLowerCase();
    const isBold = bold || tag === "b" || tag === "strong";
    const isItalic = italic || tag === "i" || tag === "em";
    // Scripts and styles have text that is not for reading.
    if (tag === "script" || tag === "style") return;
    for (const child of node.childNodes) walk(child, isBold, isItalic);
  };

  walk(new DOMParser().parseFromString(label, "text/html").body, false, false);

  // Neighbours alike in look become one piece, and the label has no space at either end.
  const merged = parts.reduce<LabelPart[]>((all, piece) => {
    const last = all[all.length - 1];
    // A space that ends one piece does not need another to begin the next.
    const part = last?.text.endsWith(" ") ? { ...piece, text: piece.text.trimStart() } : piece;
    if (part.text === "") return all;
    if (last && !last.bold === !part.bold && !last.italic === !part.italic) {
      last.text += part.text;
    } else {
      all.push({ ...part });
    }
    return all;
  }, []);
  if (merged.length > 0) merged[0].text = merged[0].text.trimStart();
  if (merged.length > 0) merged[merged.length - 1].text = merged[merged.length - 1].text.trimEnd();

  return merged.filter((part) => part.text !== "");
}

/** What a label says, without its look. */
export const labelText = (label: LabelPart[]): string => label.map((part) => part.text).join("");

const isFiniteNumber = (value: unknown): value is number =>
  typeof value === "number" && Number.isFinite(value);

/** `[lon, lat]` when both are numbers on the globe. */
const position = (lon: unknown, lat: unknown): [number, number] | undefined =>
  isFiniteNumber(lon) && isFiniteNumber(lat) && Math.abs(lon) <= 180 && Math.abs(lat) <= 90
    ? [lon, lat]
    : undefined;

/** A bounding box in degrees: finite, and with west before east and south before north. */
const toBounds = (box: unknown): Bounds | undefined => {
  if (!Array.isArray(box) || box.length < 4) return undefined;
  const southWest = position(box[0], box[1]);
  const northEast = position(box[2], box[3]);
  if (!southWest || !northEast) return undefined;

  const [west, south] = southWest;
  const [east, north] = northEast;

  return west <= east && south <= north ? [west, south, east, north] : undefined;
};

/** Below this extent (about 10 m) a place is a point, however it was described. */
const POINT_EXTENT_DEGREES = 1e-4;

/** Whether `bounds` is large enough to be worth framing, rather than flying to its centre. */
export const hasExtent = (bounds: Bounds | undefined): bounds is Bounds =>
  bounds !== undefined &&
  (bounds[2] - bounds[0] > POINT_EXTENT_DEGREES || bounds[3] - bounds[1] > POINT_EXTENT_DEGREES);

interface ServiceFeature {
  id?: number | string;
  bbox?: unknown;
  properties?: {
    label?: unknown;
    lat?: unknown;
    lon?: unknown;
    origin?: unknown;
  };
}

/** The places of a response of the search service; nothing in it is trusted to be there. */
function hitsFromResponse(data: unknown): SearchHit[] {
  const features = (data as { features?: unknown } | null)?.features;
  if (!Array.isArray(features)) {
    throw new SearchError("The search service did not answer with places");
  }

  const seen = new Set<string>();
  const hits: SearchHit[] = [];
  for (const feature of features as ServiceFeature[]) {
    const { label, lon, lat, origin } = feature?.properties ?? {};
    const at = position(lon, lat);
    if (typeof label !== "string" || !at) continue;

    const parts = parseLabel(label);
    if (parts.length === 0) continue;

    // The service lists the same place twice at times, once with a line break in its name.
    const sameAs = `${labelText(parts)}|${at[0].toFixed(5)}|${at[1].toFixed(5)}`;
    if (seen.has(sameAs)) continue;
    seen.add(sameAs);

    hits.push({
      // The ids are only unique within an origin.
      key: `${typeof origin === "string" ? origin : "place"}-${feature.id ?? hits.length}-${hits.length}`,
      label: parts,
      origin: typeof origin === "string" ? origin : undefined,
      lon: at[0],
      lat: at[1],
      bounds: toBounds(feature.bbox),
    });
  }

  return hits;
}

/**
 * Asks the swisstopo search service for the places called `text`, in `language` when the service
 * knows it. The geometry is requested in WGS84 (`sr=4326`), so a place's bounding box comes as
 * degrees and needs no reprojection here.
 *
 * Rejects with the abort reason when `signal` is aborted, and with a `SearchError` when the
 * service fails or answers with something else than places.
 */
export async function searchLocations(
  text: string,
  { signal, language }: { signal?: AbortSignal; language?: string } = {},
): Promise<SearchHit[]> {
  const params = new URLSearchParams({
    searchText: text,
    type: "locations",
    geometryFormat: "geojson",
    // The cantons are "kantone" for the service ("cantons" is refused with a 400), the
    // municipalities "gg25".
    origins: "address,gazetteer,parcel,kantone,gg25",
    sr: "4326",
    limit: "10",
  });
  if (language && SERVICE_LANGUAGES.includes(language)) params.set("lang", language);

  let data: unknown;
  try {
    const response = await fetch(`${BASE_URL}?${params}`, { signal });
    if (!response.ok) throw new SearchError(`The search service answered ${response.status}`);
    data = await response.json();
  } catch (error) {
    if (signal?.aborted || error instanceof SearchError) throw error;
    throw new SearchError(error instanceof Error ? error.message : "The search failed");
  }

  return hitsFromResponse(data);
}

/** Thousands marked the Swiss way, 2’600’000. */
const swissNumber = (value: number): string =>
  Math.round(value)
    .toString()
    .replace(/\B(?=(\d{3})+(?!\d))/g, "’");

/** A place for a coordinate the user typed, or `undefined` when the text is not one. */
export function coordinateHit(text: string): SearchHit | undefined {
  const coord = coordinateFromString(text);
  if (!coord) return undefined;

  // The extractors give x then y: longitude then latitude, easting then northing.
  let at: [number, number] | undefined;
  try {
    const [lon, lat] = proj4(coord.coordinateSystem.epsg, "EPSG:4326", [...coord.coordinate]);
    at = position(lon, lat);
  } catch {
    return undefined;
  }
  if (!at) return undefined;

  const [x, y] = coord.coordinate;
  const isDegrees = coord.coordinateSystem.epsg === "EPSG:4326";
  const where = isDegrees
    ? `${y.toFixed(5)}, ${x.toFixed(5)}`
    : `${swissNumber(x)}, ${swissNumber(y)}`;

  return {
    key: `coordinate-${coord.coordinateSystem.epsg}-${x}-${y}`,
    label: [{ text: `${coord.coordinateSystem.label} ` }, { text: where, bold: true }],
    lon: at[0],
    lat: at[1],
  };
}
