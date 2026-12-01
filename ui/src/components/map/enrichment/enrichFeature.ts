import bearing from "@turf/bearing";
import { point } from "@turf/helpers";
import type { Feature, Geometry, Position } from "geojson";
import { buildFlowArrow } from "./flowArrow";
import { smoothRing } from "./smooth";
import { EnrichLineStringMap, EnrichPolygonMap } from "./registry";
import { buildSlideArrow } from "./slideArrow";
import type { SyntheticFeature } from "./types";

/**
 * A cap at one end of a line.
 *
 * Rotated to the bearing from that end *towards its neighbour* — inwards, at both ends —
 * which is why the configured offset is added here where the arrow builders subtract it.
 */
const capFeature = (
  parentId: Feature["id"],
  kind: "start" | "end",
  at: Position,
  towards: Position,
  icon: string,
  iconRotation: number,
): SyntheticFeature => {
  const cap = point(at);
  cap.id = `${parentId}:${kind}`;
  cap.properties = {
    parent: parentId,
    // Already a fully-namespaced sprite id; do not prefix again.
    icon,
    iconRotation: bearing(point(at), point(towards)) + iconRotation,
  };
  return cap;
};

/**
 * The outline of a zone drawn as a curve, one line per ring (holes included), or nothing for a
 * zone type that is drawn with its straight edges. The style leaves the straight stroke of these
 * zone types out, so these lines are the only outline there is. Anything that has to follow the
 * outline on the map, such as the time label, must follow these and not the stored polygon.
 */
export const smoothedOutlines = (f: SyntheticFeature): SyntheticFeature[] => {
  if (EnrichPolygonMap[f.properties?.zoneType]?.smooth !== true) {
    return [];
  }

  const rings: Position[][] =
    f.geometry.type === "Polygon"
      ? f.geometry.coordinates
      : f.geometry.type === "MultiPolygon"
        ? f.geometry.coordinates.flat()
        : [];

  return rings.map((ring, index) => {
    const open = ring.slice(0, ring.length > 1 ? -1 : undefined);

    return {
      type: "Feature",
      id: `${f.id}:outline-${index}`,
      geometry: { type: "LineString", coordinates: open.length < 3 ? ring : smoothRing(open) },
      properties: { parent: f.id, color: f.properties?.color, opacity: 1 },
    };
  });
};

/**
 * The extra features a stored feature is drawn with, derived from its own geometry.
 *
 * Returns only the synthetic additions — never the feature itself, which the draw and display
 * sources render. An unregistered line or zone type yields nothing.
 */
export const enrichFeature = (f: SyntheticFeature): SyntheticFeature[] => {
  if (f === undefined) {
    return [];
  }

  const features: SyntheticFeature[] = [];

  // A single-coordinate LineString can arrive via import, and every path below reads at least
  // two vertices.
  if (f.geometry.type === "LineString" && f.geometry.coordinates.length >= 2) {
    const enrich = EnrichLineStringMap[f.properties?.lineType];
    const coordinates = f.geometry.coordinates;
    const last = coordinates.length - 1;

    if (enrich?.iconStart) {
      features.push(
        capFeature(
          f.id,
          "start",
          coordinates[0],
          coordinates[1],
          enrich.iconStart,
          enrich.iconRotation,
        ),
      );
    }
    if (enrich?.iconEnd) {
      features.push(
        capFeature(
          f.id,
          "end",
          coordinates[last],
          coordinates[last - 1],
          enrich.iconEnd,
          enrich.iconRotation,
        ),
      );
    }
    if (enrich?.slideArrow) {
      features.push(
        ...buildSlideArrow(
          f.id,
          coordinates,
          enrich.slideArrow,
          f.properties?.color,
          typeof f.properties?.arrowAt === "number" ? f.properties.arrowAt : undefined,
        ),
      );
    }
  }

  if (f.geometry.type === "Polygon" || f.geometry.type === "MultiPolygon") {
    const smooth = EnrichPolygonMap[f.properties?.zoneType]?.smooth === true;
    features.push(...smoothedOutlines(f));
    const flowArrow = EnrichPolygonMap[f.properties?.zoneType]?.flowArrow;
    if (flowArrow !== undefined) {
      // Outer rings only. A hole is interior detail, and an arrow springing off one would
      // point into the zone rather than out of it.
      const outerRings: Position[][] =
        f.geometry.type === "Polygon"
          ? [f.geometry.coordinates[0]]
          : f.geometry.coordinates.map((part) => part[0]);

      outerRings.forEach((ring, index) => {
        if (ring === undefined) {
          return;
        }
        features.push(
          // A multipart zone gets one arrow per part, so the synthetic ids must stay distinct.
          ...buildFlowArrow(
            f.id,
            outerRings.length > 1 ? `flow-${index}` : "flow",
            ring,
            flowArrow,
            f.properties?.color,
            smooth,
            typeof f.properties?.arrowAt === "number" ? f.properties.arrowAt : undefined,
          ),
        );
      });
    }
  }

  return features;
};

const smoothClosed = (ring: Position[]): Position[] => {
  const open = ring.slice(0, ring.length > 1 ? -1 : undefined);
  return open.length < 3 ? ring : smoothRing(open);
};

/**
 * The wash that shows a selected zone, shaped like the curve it is drawn with. For a zone drawn
 * as a curve the draw control's own straight wash and dotted outline are left out of the style
 * (they would show a different shape), so this stands in for them. Nothing for any other zone.
 */
export const selectionFill = (f: Feature): SyntheticFeature | undefined => {
  if (EnrichPolygonMap[f.properties?.zoneType]?.smooth !== true) {
    return undefined;
  }

  if (f.geometry.type === "Polygon") {
    return {
      type: "Feature",
      id: `${f.id}:selection`,
      geometry: { type: "Polygon", coordinates: f.geometry.coordinates.map(smoothClosed) },
      properties: { parent: f.id },
    };
  }
  if (f.geometry.type === "MultiPolygon") {
    return {
      type: "Feature",
      id: `${f.id}:selection`,
      geometry: {
        type: "MultiPolygon",
        coordinates: f.geometry.coordinates.map((part) => part.map(smoothClosed)),
      },
      properties: { parent: f.id },
    };
  }

  return undefined;
};

/**
 * The geometry a highlight (a halo, a selection ring) is drawn around: for a zone drawn as a
 * curve the curve, otherwise what was drawn. A ring around the straight edges would not follow
 * the outline that is on the map.
 */
export const outlineGeometry = <G extends Geometry>(f: Feature<G>): Geometry =>
  selectionFill(f as Feature)?.geometry ?? f.geometry;
