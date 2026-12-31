import { faLocationDot, faSearch } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { Fragment, useCallback, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Marker, type MapRef, useMap } from "react-map-gl/maplibre";
import {
  coordinateHit,
  hasExtent,
  labelText,
  type LabelPart,
  searchLocations,
  type Bounds,
  type SearchHit,
} from "./locationSearch";

/** How long typing has to pause before the search service is asked. */
const DEBOUNCE_MS = 300;
/** Shorter text finds too much to be of use. */
const MIN_QUERY_LENGTH = 2;
/** How close the map comes to a place that has no extent, or whose extent is tiny. */
const POINT_ZOOM = 17;
/** The air around a framed place, in pixels. */
const FRAME_PADDING = 40;
const FLIGHT_MS = 2500;
/** Zoomed out further than this, the map shows no place the user is at, so no place is near it. */
const NEARBY_MIN_ZOOM = 12;
/** The view is enlarged by this much of its size on each side: a street just off screen is near. */
const NEARBY_MARGIN = 0.5;

/** What the places nearest to the map are searched in, or nothing when the map is zoomed out. */
function nearView(map: MapRef | undefined): Bounds | undefined {
  if (!map || map.getZoom() < NEARBY_MIN_ZOOM) return undefined;

  const view = map.getBounds();
  const [west, south, east, north] = [
    view.getWest(),
    view.getSouth(),
    view.getEast(),
    view.getNorth(),
  ];
  const [dx, dy] = [(east - west) * NEARBY_MARGIN, (north - south) * NEARBY_MARGIN];

  return [west - dx, south - dy, east + dx, north + dy];
}

type Status = "idle" | "loading" | "ready" | "error";

/** The origins whose labels do not say what they are: the canton of Bern, the municipality of Bern, the postcode 3011. */
const KIND_ORIGINS = ["kantone", "gg25", "zipcode"];

/** A label as the service writes it: the kind of place in italics, its name in bold. */
function Label({ parts }: { parts: LabelPart[] }) {
  return parts.map((part, index) => {
    let node: React.ReactNode = part.text;
    if (part.italic) node = <i>{node}</i>;
    if (part.bold) node = <b>{node}</b>;

    // The parts have no identity but their place in the label.
    // oxlint-disable-next-line react/no-array-index-key
    return <Fragment key={index}>{node}</Fragment>;
  });
}

function SearchControl() {
  const { t } = useTranslation();
  const { current: map } = useMap();
  // Where the last search took the map, so the place can still be found once the map has settled.
  const [found, setFound] = useState<{ lng: number; lat: number; label: string } | undefined>();
  const [input, setInput] = useState("");
  const [hits, setHits] = useState<SearchHit[]>([]);
  // What the hits were found for, so Enter does not take the first of an earlier search.
  const [hitsFor, setHitsFor] = useState("");
  const [status, setStatus] = useState<Status>("idle");
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const wrapper = useRef<HTMLDivElement>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const request = useRef<AbortController | undefined>(undefined);
  // Enter was pressed before the results of what is typed arrived: take the first one when they do.
  const chooseFirst = useRef(false);
  const id = useId();
  const listId = `${id}-results`;

  /** The label of a hit, with its kind in italics (as the service does for places) where it has none. */
  const labelOf = useCallback(
    (hit: SearchHit): LabelPart[] =>
      hit.origin !== undefined && KIND_ORIGINS.includes(hit.origin)
        ? [{ text: t(`mapSearch.kind.${hit.origin}`), italic: true }, { text: " " }, ...hit.label]
        : hit.label,
    [t],
  );

  /** Whether the user is still at the control: what arrives later does not open a list elsewhere. */
  const hasFocus = () => wrapper.current?.contains(document.activeElement) ?? false;

  /** Calls off the search the typing has scheduled and the one that is under way. */
  const cancelPending = useCallback(() => {
    clearTimeout(timer.current);
    timer.current = undefined;
    request.current?.abort();
    request.current = undefined;
    chooseFirst.current = false;
  }, []);

  // A search that outlives the control would set the state of something that is gone.
  useEffect(() => cancelPending, [cancelPending]);

  const choose = useCallback(
    (target: SearchHit) => {
      cancelPending();
      setFound({ lng: target.lon, lat: target.lat, label: labelText(labelOf(target)) });
      if (hasExtent(target.bounds)) {
        const [west, south, east, north] = target.bounds;
        map?.fitBounds(
          [
            [west, south],
            [east, north],
          ],
          { padding: FRAME_PADDING, maxZoom: POINT_ZOOM, animate: true, duration: FLIGHT_MS },
        );
      } else {
        map?.flyTo({
          center: [target.lon, target.lat],
          zoom: POINT_ZOOM,
          animate: true,
          duration: FLIGHT_MS,
        });
      }
      setHits([]);
      setHitsFor("");
      setStatus("idle");
      setOpen(false);
      setActive(-1);
      setInput("");
    },
    [map, cancelPending, labelOf],
  );

  const runSearch = useCallback(
    (text: string) => {
      // The wish to take the first result belongs to this search, so it survives the abort.
      const wantsFirst = chooseFirst.current;
      cancelPending();
      chooseFirst.current = wantsFirst;
      const controller = new AbortController();
      request.current = controller;
      setStatus("loading");
      setOpen(hasFocus());

      searchLocations(text, { signal: controller.signal, near: nearView(map) })
        .then((found) => {
          if (controller.signal.aborted) return;
          setHits(found);
          setHitsFor(text);
          setStatus("ready");
          setActive(-1);
          setOpen(hasFocus());
          const takeFirst = chooseFirst.current;
          chooseFirst.current = false;
          if (takeFirst && found[0]) choose(found[0]);
        })
        .catch(() => {
          // An aborted search is one that was replaced or called off: nothing to say about it.
          if (controller.signal.aborted) return;
          chooseFirst.current = false;
          setHits([]);
          setHitsFor("");
          setStatus("error");
          setActive(-1);
          setOpen(hasFocus());
        });
    },
    [cancelPending, choose, map],
  );

  const onChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const value = e.target.value;
    const text = value.trim();
    setInput(value);
    cancelPending();
    setActive(-1);

    // A coordinate needs no search service: it is offered as typed.
    const coordinate = text === "" ? undefined : coordinateHit(text);
    if (coordinate) {
      setHits([coordinate]);
      setHitsFor(text);
      setStatus("ready");
      setOpen(true);
      return;
    }

    if (text.length < MIN_QUERY_LENGTH) {
      setHits([]);
      setHitsFor("");
      setStatus("idle");
      setOpen(false);
      return;
    }

    // What was found before stays until the new answer is there, so the list does not flicker.
    timer.current = setTimeout(() => runSearch(text), DEBOUNCE_MS);
  };

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    const text = input.trim();
    // What is listed was found for what is typed: while typing goes on, the list still shows what
    // was found for the text before, which is not what Enter or the arrow keys are for.
    const current = hitsFor === text;

    if (e.key === "Enter") {
      e.preventDefault();
      if (current && open && hits[active]) {
        choose(hits[active]);
      } else if (current && hits[0]) {
        choose(hits[0]);
      } else if (text.length >= MIN_QUERY_LENGTH) {
        // Not answered yet: ask at once and take the first place of the answer.
        cancelPending();
        chooseFirst.current = true;
        runSearch(text);
      }
    } else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      if (hits.length === 0 || !current) return;
      e.preventDefault();
      setOpen(true);
      const step = e.key === "ArrowDown" ? 1 : -1;
      setActive((current) =>
        current === -1 && step === -1
          ? hits.length - 1
          : (current + step + hits.length) % hits.length,
      );
    } else if (e.key === "Escape") {
      // Dismissing also calls off what is on its way: a search that is waiting or under way, and
      // the wish to take its first place. Neither may open the list or move the map afterwards.
      const working = timer.current !== undefined || status === "loading";
      if (!open && !working) return;
      e.preventDefault();
      cancelPending();
      if (working) setStatus("idle");
      setOpen(false);
      setActive(-1);
    }
  };

  // Clicking anywhere else, the map included, closes the list.
  useEffect(() => {
    if (!open) return;

    const onPointerDown = (e: PointerEvent) => {
      if (!wrapper.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);

    return () => document.removeEventListener("pointerdown", onPointerDown);
  }, [open]);

  const listOpen = open && hits.length > 0;
  const message =
    !open || hits.length > 0
      ? undefined
      : status === "loading"
        ? t("mapSearch.searching")
        : status === "error"
          ? t("mapSearch.error")
          : status === "ready"
            ? t("mapSearch.noResults")
            : undefined;

  return (
    <div className="mt-3 flex items-center justify-center">
      {found && (
        <Marker longitude={found.lng} latitude={found.lat} anchor="bottom">
          {/* Clicking the pin takes it away again. */}
          <button
            type="button"
            title={found.label}
            aria-label={t("close")}
            className="cursor-pointer text-[32px] leading-none text-red-600 drop-shadow-[0_1px_2px_rgba(0,0,0,0.5)]"
            onClick={() => setFound(undefined)}
          >
            <FontAwesomeIcon icon={faLocationDot} />
          </button>
        </Marker>
      )}
      <div
        className="relative"
        data-tour="map-search"
        ref={wrapper}
        onBlur={(e) => {
          if (!wrapper.current?.contains(e.relatedTarget as Node | null)) setOpen(false);
        }}
      >
        <div className="flex">
          <div className="relative flex-1">
            <input
              className="w-full rounded border border-gray-300 bg-white py-1.5 pr-3 pl-9 text-sm text-gray-900 focus:ring-1 focus:ring-blue-500 focus:outline-none"
              type="search"
              role="combobox"
              aria-label={t("mapSearch.label")}
              aria-autocomplete="list"
              aria-expanded={listOpen}
              aria-controls={listOpen ? listId : undefined}
              aria-activedescendant={listOpen && active >= 0 ? `${listId}-${active}` : undefined}
              aria-busy={status === "loading"}
              autoComplete="off"
              value={input}
              placeholder={t("mapSearch.placeholder")}
              onChange={onChange}
              onKeyDown={onKeyDown}
              onFocus={() => {
                if (hits.length > 0 && hitsFor === input.trim()) setOpen(true);
              }}
            />
            <span className="pointer-events-none absolute inset-y-0 left-0 flex w-9 items-center justify-center text-sm text-gray-400">
              <FontAwesomeIcon icon={faSearch} />
            </span>
          </div>
        </div>
        {listOpen && (
          /* eslint-disable jsx-a11y/prefer-tag-over-role, jsx-a11y/no-noninteractive-element-to-interactive-role -- a listbox of rich rows (the label is in bold and italics) cannot be a native <select> */
          <ul
            id={listId}
            role="listbox"
            aria-label={t("mapSearch.label")}
            className="absolute right-0 left-0 z-50 mt-1 rounded border border-gray-200 bg-white shadow-lg"
          >
            {hits.map((hit, index) => (
              <li
                key={hit.key}
                id={`${listId}-${index}`}
                role="option"
                aria-selected={index === active}
                // The input keeps the focus, so the click does not blur it before it counts.
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => choose(hit)}
                className={`block cursor-pointer px-3 py-2 text-sm text-gray-900 hover:bg-gray-100 ${index === active ? "bg-gray-100" : ""}`}
              >
                <Label parts={labelOf(hit)} />
              </li>
            ))}
          </ul>
          /* eslint-enable jsx-a11y/prefer-tag-over-role, jsx-a11y/no-noninteractive-element-to-interactive-role */
        )}
        {message && (
          <output className="absolute right-0 left-0 z-50 mt-1 block rounded border border-gray-200 bg-white px-3 py-2 text-sm text-gray-600 shadow-lg">
            {message}
          </output>
        )}
      </div>
    </div>
  );
}

export default SearchControl;
