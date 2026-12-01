import type { Feature, FeatureCollection } from "geojson";
import dayjs from "dayjs";
import { useContext, useMemo, useState } from "react";
import { Layer, Source } from "react-map-gl/maplibre";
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
  const [mountedAt] = useState(() => new Date());
  // The labels only depend on the day of the reference, so only a change of day rebuilds them.
  const referenceDay = dayjs(asOf ?? mountedAt)
    .startOf("day")
    .valueOf();

  const data = useMemo<FeatureCollection>(() => {
    const reference = new Date(referenceDay);
    const features: Feature[] = [];
    for (const { layer, isVisible } of state.layers) {
      if (!isVisible || !layer) continue;

      for (const f of layer.features) {
        if (!f?.placedAt) continue;

        features.push({
          type: "Feature",
          id: f.id,
          geometry: f.geometry,
          properties: {
            color: f.properties?.color,
            timeLabel: formatTimeLabel(f.placedAt, reference),
          },
        });
      }
    }

    return { type: "FeatureCollection", features };
  }, [state.layers, referenceDay]);

  return (
    <Source id={SOURCE_ID} type="geojson" data={data}>
      {STYLE.map((style) => (
        <Layer key={style.id} {...style} />
      ))}
    </Source>
  );
}
