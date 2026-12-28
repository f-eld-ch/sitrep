import { render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { describe, expect, it, vi } from "vitest";
import type { Layer } from "types/layer";
import { LayerContext, type LayerState } from "../LayerContext";
import { MapTimeContext } from "../MapTimeContext";
import { TimeLabels } from "./TimeLabels";

vi.mock("react-map-gl/maplibre", () => ({
  Source: ({ data, children }: { data: unknown; children: ReactNode }) => (
    <div data-testid="source" data-features={JSON.stringify(data)}>
      {children}
    </div>
  ),
  Layer: ({ id }: { id: string }) => <i data-testid={id} />,
}));

const feature = (id: string, placedAt?: Date, color?: string) => ({
  id,
  geometry: { type: "Point" as const, coordinates: [8, 47] },
  properties: { color },
  placedAt,
});
const layer = (features: ReturnType<typeof feature>[]) =>
  ({ id: "l", kind: "STANDARD", features }) as unknown as Layer;

function setup(layers: LayerState["layers"], asOf?: Date) {
  const state = { layers, pendingFeatures: [], removedFeatures: [] } as unknown as LayerState;

  return render(
    <MapTimeContext.Provider value={{ asOf }}>
      <LayerContext.Provider value={{ state, dispatch: vi.fn() }}>
        <TimeLabels />
      </LayerContext.Provider>
    </MapTimeContext.Provider>,
  );
}

const zoneFeature = (placedAt: Date) => ({
  id: "zone",
  geometry: {
    type: "Polygon" as const,
    coordinates: [
      [
        [8, 47],
        [8.01, 47],
        [8.01, 47.01],
        [8, 47.01],
        [8, 47],
      ],
    ],
  },
  properties: { color: "#0000ff", zoneType: "UeberschwemmtesGebiet" },
  placedAt,
});

const labels = () =>
  JSON.parse(screen.getByTestId("source").dataset.features ?? "{}").features.map(
    (f: { properties: { timeLabel: string; color?: string } }) => [
      f.properties.timeLabel,
      f.properties.color,
    ],
  );

describe("TimeLabels", () => {
  const asOf = new Date(2026, 9, 10, 18, 0);

  it("writes the first time in the feature colour, with the date only on another day", () => {
    setup(
      [
        {
          layer: layer([
            feature("a", new Date(2026, 9, 10, 8, 15), "#ff0000"),
            feature("b", new Date(2026, 9, 9, 7, 30), "#00ff00"),
          ]),
          isVisible: true,
        },
      ],
      asOf,
    );

    expect(labels()).toEqual([
      ["08:15", "#ff0000"],
      ["09.10.2026 07:30", "#00ff00"],
    ]);
  });

  it("labels a zone drawn as a curve along the curve, not along its stored polygon", () => {
    setup(
      [{ layer: layer([zoneFeature(new Date(2026, 9, 10, 8, 15))] as never), isVisible: true }],
      asOf,
    );

    const [shape] = JSON.parse(screen.getByTestId("source").dataset.features ?? "{}").features;

    expect(shape.geometry.type).toBe("LineString");
    // Far more points than the five of the polygon: it follows the rounded outline.
    expect(shape.geometry.coordinates.length).toBeGreaterThan(5);
    expect(shape.properties).toEqual({ color: "#0000ff", timeLabel: "08:15" });
  });

  it("labels a zone type drawn with straight edges along its polygon", () => {
    const straight = zoneFeature(new Date(2026, 9, 10, 8, 15));
    straight.properties.zoneType = "Other";
    setup([{ layer: layer([straight] as never), isVisible: true }], asOf);

    const [shape] = JSON.parse(screen.getByTestId("source").dataset.features ?? "{}").features;

    expect(shape.geometry.type).toBe("Polygon");
  });

  it("skips features without a time and layers that are hidden", () => {
    setup(
      [
        { layer: layer([feature("a")]), isVisible: true },
        { layer: layer([feature("b", new Date(2026, 9, 10, 8, 15))]), isVisible: false },
      ],
      asOf,
    );

    expect(labels()).toEqual([]);
  });

  it("has a layer for symbols and one for lines and areas", () => {
    setup([], asOf);

    expect(screen.getByTestId("time-label-point")).toBeInTheDocument();
    expect(screen.getByTestId("time-label-shape")).toBeInTheDocument();
  });
});
