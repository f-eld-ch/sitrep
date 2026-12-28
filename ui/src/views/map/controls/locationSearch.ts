import proj4 from "proj4";
import { coordinateFromString } from "utils/coordinates";

const BASE_URL = "https://api3.geo.admin.ch/rest/services/ech/SearchServer";

/**
 * What is searched, as the service names it: the postcodes, the addresses, the places of the
 * gazetteer, the cantons ("kantone": "cantons" is refused with a 400) and the municipalities
 * ("gg25"). Parcels are left out on purpose: they are found by their number, so a postcode or a
 * house number brings up the parcels of every municipality with it.
 */
const ORIGINS = "zipcode,address,gazetteer,kantone,gg25";

/**
 * What is searched near the map. Only what is somewhere in particular: a canton or a municipality
 * that has the map inside it is near any map, and would be listed in front of the one that was
 * meant ("Bern" with the map on Thun) for being so.
 */
const NEARBY_ORIGINS = "address,gazetteer";

/** The service refuses a text of more words than this. */
const MAX_WORDS = 10;
/** How many places are listed. */
const LIMIT = 10;
/** How many of them are the places nearest to what the map shows, listed first. */
const NEARBY_LIMIT = 4;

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

/** A place as it comes out of a response, before it has its place in the list. */
type Found = Omit<SearchHit, "key"> & { id: number | string | undefined };

/** The box of an LV95 box, in degrees: its four corners, as the grid is turned against north. */
function lv95ToDegrees(box: unknown): Bounds | undefined {
  if (!Array.isArray(box) || box.length < 4 || !box.every(isFiniteNumber)) return undefined;

  const [west, south, east, north] = box as number[];
  const corners = [
    [west, south],
    [east, south],
    [west, north],
    [east, north],
  ].map(([x, y]) => proj4("EPSG:2056", "EPSG:4326", [x, y]));
  const lons = corners.map(([lon]) => lon);
  const lats = corners.map(([, lat]) => lat);

  return toBounds([Math.min(...lons), Math.min(...lats), Math.max(...lons), Math.max(...lats)]);
}

/**
 * The places of a response of the search service; nothing in it is trusted to be there.
 * `boxIn` is the projection the boxes of the places are in: `lat` and `lon` are degrees whichever
 * projection was asked for, but a box comes in the one that was.
 */
function foundInResponse(data: unknown, boxIn: "4326" | "2056"): Found[] {
  const features = (data as { features?: unknown } | null)?.features;
  if (!Array.isArray(features)) {
    throw new SearchError("The search service did not answer with places");
  }

  const found: Found[] = [];
  for (const feature of features as ServiceFeature[]) {
    const { label, lon, lat, origin } = feature?.properties ?? {};
    const at = position(lon, lat);
    if (typeof label !== "string" || !at) continue;

    const parts = parseLabel(label);
    if (parts.length === 0) continue;

    found.push({
      id: feature.id,
      label: parts,
      origin: typeof origin === "string" ? origin : undefined,
      lon: at[0],
      lat: at[1],
      bounds: boxIn === "4326" ? toBounds(feature.bbox) : lv95ToDegrees(feature.bbox),
    });
  }

  return found;
}

/** The first `MAX_WORDS` words: the service refuses more, and what follows is rarely needed. */
const limitWords = (text: string): string => text.trim().split(/\s+/).slice(0, MAX_WORDS).join(" ");

interface Request {
  text: string;
  limit: number;
  signal?: AbortSignal;
  /** Only the places inside this box (degrees), nearest to its middle first. */
  near?: Bounds;
}

/** One request to the service, and what it found. */
async function request({ text, limit, signal, near }: Request): Promise<Found[]> {
  // Places come in degrees, so their box needs no reprojection. The service takes a box only in
  // the Swiss grids and only with the same projection for the places, so a request for the places
  // near the map is made in LV95 and its boxes are projected back.
  const params = new URLSearchParams({
    searchText: limitWords(text),
    type: "locations",
    geometryFormat: "geojson",
    origins: near ? NEARBY_ORIGINS : ORIGINS,
    sr: near ? "2056" : "4326",
    limit: String(limit),
  });
  if (near) {
    // The grid is turned against north, so the box of the corners is not the box of two of them.
    const [west, south, east, north] = near;
    const corners = [
      [west, south],
      [east, south],
      [west, north],
      [east, north],
    ].map(([lon, lat]) => proj4("EPSG:4326", "EPSG:2056", [lon, lat]));
    const xs = corners.map(([x]) => x);
    const ys = corners.map(([, y]) => y);
    params.set(
      "bbox",
      [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)]
        .map(Math.round)
        .join(","),
    );
    params.set("sortbbox", "true");
  }

  let data: unknown;
  try {
    const response = await fetch(`${BASE_URL}?${params}`, { signal });
    if (!response.ok) throw new SearchError(`The search service answered ${response.status}`);
    data = await response.json();
  } catch (error) {
    if (signal?.aborted || error instanceof SearchError) throw error;
    throw new SearchError(error instanceof Error ? error.message : "The search failed");
  }

  return foundInResponse(data, near ? "2056" : "4326");
}

/**
 * Asks the swisstopo search service for the places called `text`.
 *
 * With `near`, the bounds of what the map shows (degrees), the places nearest to them come
 * first: a street name is rarely wanted in a place that is not where the map is. The service
 * only filters by a box, it does not prefer it, so those are a second request, made at the same
 * time as the one for the whole country, and a few of them go in front of its places. Failing to
 * find places near the map is no failure of the search.
 *
 * Rejects with the abort reason when `signal` is aborted, and with a `SearchError` when the
 * service fails or answers with something else than places.
 */
export async function searchLocations(
  text: string,
  { signal, near }: { signal?: AbortSignal; near?: Bounds } = {},
): Promise<SearchHit[]> {
  // The two requests share a signal of their own: when the search of the whole country fails,
  // the one near the map is called off, and the caller's signal calls off both.
  const requests = new AbortController();
  const callOff = () => requests.abort(signal?.reason);
  if (signal?.aborted) callOff();
  else signal?.addEventListener("abort", callOff, { once: true });

  let everywhere: Found[];
  let nearby: Found[];
  try {
    [everywhere, nearby] = await Promise.all([
      request({ text, limit: LIMIT, signal: requests.signal }),
      near
        ? request({ text, limit: NEARBY_LIMIT, signal: requests.signal, near }).catch((error) => {
            if (requests.signal.aborted) throw error;
            return [] as Found[];
          })
        : Promise.resolve([] as Found[]),
    ]);
  } finally {
    signal?.removeEventListener("abort", callOff);
    // Nothing is left under way when it went well; when it did not, this is what calls it off.
    requests.abort();
  }

  // The service lists the same place twice at times, once with a line break in its name, and a
  // place near the map is also among those of the whole country.
  const seen = new Set<string>();
  const hits: SearchHit[] = [];
  for (const place of [...nearby, ...everywhere]) {
    const sameAs = `${labelText(place.label)}|${place.lon.toFixed(5)}|${place.lat.toFixed(5)}`;
    if (seen.has(sameAs) || hits.length >= LIMIT) continue;
    seen.add(sameAs);

    // The ids are only unique within an origin, and not between the two requests.
    const { id, ...hit } = place;
    hits.push({ ...hit, key: `${hit.origin ?? "place"}-${id ?? ""}-${hits.length}` });
  }

  return hits;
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
