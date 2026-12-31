import MapboxDraw from "@mapbox/mapbox-gl-draw";
import { useContext, useEffect, useMemo, useRef } from "react";
import { type ControlPosition, useControl } from "react-map-gl/maplibre";
import { type DrawEvent, type DrawEventListener, bindDrawEvents } from "../drawEvents";
import { LayerContext } from "../LayerContext";
import type { CombineFeatureEvent, FeatureEvent } from "../Map";

type DrawControlProps = ConstructorParameters<typeof MapboxDraw>[0] & {
  position?: ControlPosition;
  onCreate: (e: FeatureEvent, layer: string) => void;
  onUpdate: (e: FeatureEvent) => void;
  onDelete: (e: FeatureEvent) => void;
  onCombine: (e: CombineFeatureEvent) => void;
  onSelectionChange: (e: FeatureEvent) => void;
  activeLayer: string;
};

function DrawControl(props: DrawControlProps) {
  const { dispatch } = useContext(LayerContext);
  const { activeLayer, onCreate, onDelete, onUpdate, onSelectionChange, onCombine } = props;

  /**
   * `useControl` binds its handlers exactly once (its effect has an empty dep array), so
   * binding the props directly would freeze the first render's closures — which is why
   * `draw.create` used to be re-bound by a separate effect on every change, at the risk
   * of being bound twice. Routing every handler through a ref means the bindings can stay
   * stable while still calling the current callbacks.
   */
  const latest = useRef({
    activeLayer,
    onCreate,
    onDelete,
    onUpdate,
    onSelectionChange,
    onCombine,
  });
  // Refreshed in an effect rather than assigned during render: writing a ref while rendering
  // is not safe under concurrent rendering. No dependency array, so it runs after every
  // commit — and the listeners only read it when a map event fires, which is always later.
  useEffect(() => {
    latest.current = { activeLayer, onCreate, onDelete, onUpdate, onSelectionChange, onCombine };
  });

  const listeners = useMemo<ReadonlyArray<[DrawEvent, DrawEventListener]>>(
    () => [
      ["draw.create", (e: never) => latest.current.onCreate(e, latest.current.activeLayer)],
      ["draw.update", (e: never) => latest.current.onUpdate(e)],
      ["draw.delete", (e: never) => latest.current.onDelete(e)],
      ["draw.combine", (e: never) => latest.current.onCombine(e)],
      ["draw.uncombine", (e: never) => latest.current.onCombine(e)],
      ["draw.selectionchange", (e: never) => latest.current.onSelectionChange(e)],
    ],
    [],
  );

  /**
   * The factory must be side-effect free.
   *
   * `useControl` creates the control inside `useMemo`, which React StrictMode
   * double-invokes — so calling `setState` in here built two MapboxDraw instances and
   * could publish the one `useControl` discarded. That instance was never added to the
   * map, so it has no internal store, and every later call failed with
   * "Cannot read properties of undefined". Take the instance from the return value
   * instead: that is the one actually attached to the map.
   */
  // @ts-expect-error - Map$1 issue in definitivelyTyped: https://github.com/DefinitelyTyped/DefinitelyTyped/pull/70497
  const draw = useControl<MapboxDraw>(
    () => {
      const control = new MapboxDraw(props);
      // Marks the buttons of the draw tools for the tours, as they are not rendered by React.
      const onAdd = control.onAdd.bind(control);
      control.onAdd = (map) => {
        const container = onAdd(map);
        container.dataset.tour = "map-draw";
        return container;
      };
      return control;
    },
    ({ map }) => bindDrawEvents(map, "on", listeners),
    ({ map }) => bindDrawEvents(map, "off", listeners),
    { position: props.position },
  );

  /**
   * Publish the control for the rest of the map to use, and retract it on unmount so no
   * consumer keeps a reference to a control that has been removed from the map.
   */
  useEffect(() => {
    if (!draw) return;
    dispatch({ type: "SET_DRAW", payload: { draw } });
    return () => {
      dispatch({ type: "SET_DRAW", payload: { draw: undefined } });
    };
  }, [draw, dispatch]);

  return null;
}
export default DrawControl;
