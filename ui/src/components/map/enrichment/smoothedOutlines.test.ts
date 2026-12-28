import type { Feature, MultiPolygon, Polygon } from "geojson";
import { describe, expect, it } from "vitest";
import { smoothedOutlines } from "./enrichFeature";
import { SMOOTH_SAMPLES } from "./smooth";

const square = [
  [0, 0],
  [10, 0],
  [10, 10],
  [0, 10],
  [0, 0],
];

const zone = (zoneType: string, geometry: Polygon | MultiPolygon): Feature => ({
  type: "Feature",
  id: "z",
  geometry,
  properties: { zoneType, color: "#0000ff" },
});

describe("smoothedOutlines", () => {
  it("is empty for a zone type drawn with straight edges", () => {
    expect(smoothedOutlines(zone("Other", { type: "Polygon", coordinates: [square] }))).toEqual([]);
  });

  it("is empty for something that is not an area", () => {
    expect(
      smoothedOutlines({
        type: "Feature",
        geometry: { type: "Point", coordinates: [0, 0] },
        properties: { zoneType: "UeberschwemmtesGebiet" },
      }),
    ).toEqual([]);
  });

  it("gives a rounded line through the vertices of a smoothed zone, closed", () => {
    const [outline, ...rest] = smoothedOutlines(
      zone("UeberschwemmtesGebiet", { type: "Polygon", coordinates: [square] }),
    );

    expect(rest).toEqual([]);
    expect(outline.id).toBe("z:outline-0");
    expect(outline.properties).toMatchObject({ parent: "z", color: "#0000ff" });
    expect(outline.geometry.type).toBe("LineString");

    const coordinates = (outline.geometry as { coordinates: number[][] }).coordinates;
    // Four edges of SMOOTH_SAMPLES points, plus the first point again to close it.
    expect(coordinates).toHaveLength(4 * SMOOTH_SAMPLES + 1);
    expect(coordinates[0]).toEqual(coordinates[coordinates.length - 1]);
    // More than the polygon's own five points: it is a curve, not the straight edges.
    expect(coordinates.length).toBeGreaterThan(square.length);
  });

  it("gives one line per ring of every part, holes included", () => {
    const hole = [
      [4, 4],
      [6, 4],
      [6, 6],
      [4, 6],
      [4, 4],
    ];
    const outlines = smoothedOutlines(
      zone("UeberschwemmtesGebiet", {
        type: "MultiPolygon",
        coordinates: [[square, hole], [square]],
      }),
    );

    expect(outlines.map((o) => o.id)).toEqual(["z:outline-0", "z:outline-1", "z:outline-2"]);
  });
});
