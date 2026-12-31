import { type Tour, useTour } from "components/tour";

/** The tour of the Lagebild. Most of it is about drawing, so it needs the draw tools on the map. */
export const mapTour: Tour = {
  id: "map",
  version: 1,
  steps: [
    {
      title: "tour.map.welcome.title",
      description: "tour.map.welcome.description",
    },
    {
      target: "map-search",
      title: "tour.map.search.title",
      description: "tour.map.search.description",
    },
    {
      target: "map-draw",
      title: "tour.map.draw.title",
      description: "tour.map.draw.description",
      side: "left",
    },
    {
      target: "map-layers",
      title: "tour.map.layers.title",
      description: "tour.map.layers.description",
      side: "left",
    },
    {
      target: "map-style",
      title: "tour.map.style.title",
      description: "tour.map.style.description",
      side: "left",
    },
    {
      target: "map-timeline",
      title: "tour.map.timeline.title",
      description: "tour.map.timeline.description",
      side: "top",
    },
  ],
};

/** Makes the map tour the tour of the page; rendered only while the draw tools are on the map. */
export function MapTour() {
  useTour(mapTour);
  return null;
}
