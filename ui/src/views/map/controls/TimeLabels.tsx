import type { Feature, FeatureCollection } from "geojson";
import { useContext, useMemo } from "react";
import { Layer, Source } from "react-map-gl/maplibre";
import { smoothedOutlines } from "components/map/enrichment/enrichFeature";
import { LayerContext } from "../LayerContext";
import { MapTimeContext } from "../MapTimeContext";
import { createTimeLabelStyle } from "../styleGenerator";
import { formatTimeLabel } from "../timeLabel";

const SOURCE_ID = "time-labels";
const STYLE = createTimeLabelStyle();

/**
 * The time each drawing first appeared, written on the map in the drawing's colour. It is the
 * time of the first message the drawing was made for, or the time the user gave it on the free map;
 * moving or restyling it later does not change it. Same day as the timeline slider shows (or today when live): the clock time only.
 */
export function TimeLabels() {
  const { state } = useContext(LayerContext);
  const { asOf } = useContext(MapTimeContext);
  // Live follows the clock only as far as the day: re-reading it on every render is enough.
  const reference = asOf ?? new Date();

  const data = useMemo<FeatureCollection>(() => {
    const features: Feature[] = [];
    for (const { layer, isVisible } of state.layers) {
      if (!isVisible || !layer) continue;

      for (const f of layer.features) {
        if (!f?.placedAt) continue;

        const properties = {
          color: f.properties?.color,
          timeLabel: formatTimeLabel(f.placedAt, reference),
        };

        // A zone drawn as a curve is labelled along the curve, not along the polygon it is stored
        // as: the straight edges are not on the map.
        const outlines = smoothedOutlines({
          type: "Feature",
          id: f.id,
          geometry: f.geometry,
          properties: f.properties,
        });
        if (outlines.length > 0) {
          for (const outline of outlines) {
            features.push({ ...outline, properties });
          }
          continue;
        }

        features.push({ type: "Feature", id: f.id, geometry: f.geometry, properties });
      }
    }

    return { type: "FeatureCollection", features };
    // The label only depends on the day of the reference, so a new Date each render must not rebuild it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [state.layers, reference.toDateString()]);

  return (
    <Source id={SOURCE_ID} type="geojson" data={data}>
      {STYLE.map((style) => (
        <Layer key={style.id} {...style} />
      ))}
    </Source>
  );
}
