import type { TourCompletion } from "types";
import type { ListTourCompletionsQuery } from "gql/next";
import { toDate } from "../common/mapper";

type WireTourCompletion = ListTourCompletionsQuery["tourCompletions"][0];

export function toTourCompletion(w: WireTourCompletion): TourCompletion {
  return { tourId: w.tourId, version: w.version, completedAt: toDate(w.completedAt) };
}
