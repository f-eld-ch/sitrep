import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import SearchControl from "./Searchbox";

const mocks = vi.hoisted(() => ({
  flyTo: vi.fn(),
  fitBounds: vi.fn(),
  map: { current: undefined as unknown },
  zoom: { current: 10 },
}));

vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));
vi.mock("react-map-gl/maplibre", () => ({
  useMap: () => ({ current: mocks.map.current }),
  Marker: ({
    longitude,
    latitude,
    children,
  }: {
    longitude: number;
    latitude: number;
    children: React.ReactNode;
  }) => (
    <div data-testid="marker" data-lng={longitude} data-lat={latitude}>
      {children}
    </div>
  ),
}));

const fetchMock = vi.fn();

const geoAdminResult = (
  id: number,
  label: string,
  lon: number,
  lat: number,
  extra: { bbox?: number[]; origin?: string } = {},
) => ({
  id,
  bbox: extra.bbox,
  geometry: { type: "Point", coordinates: [lon, lat] },
  properties: { label, lon, lat, origin: extra.origin ?? "gazetteer" },
});

/** The service answers with these places. */
const respond = (features: unknown[]) =>
  fetchMock.mockResolvedValue({ ok: true, json: () => Promise.resolve({ features }) });

const DEBOUNCE_MS = 300;
const input = () => screen.getByRole("combobox");
const type = (value: string) => {
  // the user is at the control when typing: what arrives later opens the list only then
  act(() => input().focus());
  fireEvent.change(input(), { target: { value } });
};
const press = (key: string) => fireEvent.keyDown(input(), { key });
const settle = () => act(() => vi.advanceTimersByTimeAsync(DEBOUNCE_MS));
const options = () => screen.queryAllByRole("option");

beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal("fetch", fetchMock);
  fetchMock.mockReset();
  mocks.flyTo.mockReset();
  mocks.fitBounds.mockReset();
  mocks.zoom.current = 10;
  mocks.map.current = {
    flyTo: mocks.flyTo,
    fitBounds: mocks.fitBounds,
    getZoom: () => mocks.zoom.current,
    // what the map of Bern shows
    getBounds: () => ({
      getWest: () => 7.4,
      getSouth: () => 46.93,
      getEast: () => 7.48,
      getNorth: () => 46.97,
    }),
  };
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("Searchbox", () => {
  describe("asking the search service", () => {
    it("searches the geo.admin.ch locations for what is typed, once typing has paused", async () => {
      respond([]);
      render(<SearchControl />);

      type("Bern");
      expect(fetchMock).not.toHaveBeenCalled();
      await act(() => vi.advanceTimersByTimeAsync(DEBOUNCE_MS - 1));
      expect(fetchMock).not.toHaveBeenCalled();
      await act(() => vi.advanceTimersByTimeAsync(1));

      expect(fetchMock).toHaveBeenCalledTimes(1);
      const url = new URL(fetchMock.mock.calls[0][0]);
      expect(url.origin + url.pathname).toBe(
        "https://api3.geo.admin.ch/rest/services/ech/SearchServer",
      );
      expect(Object.fromEntries(url.searchParams)).toEqual({
        searchText: "Bern",
        type: "locations",
        geometryFormat: "geojson",
        origins: "zipcode,address,gazetteer,kantone,gg25",
        // places come in degrees, so their extent needs no reprojection
        sr: "4326",
        limit: "10",
      });
    });

    it("asks for the places near the map as well, once it is zoomed in", async () => {
      respond([]);
      mocks.zoom.current = 14;
      render(<SearchControl />);

      type("Bahnhofstrasse");
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(2);
      const nearby = fetchMock.mock.calls
        .map(([url]) => new URL(url).searchParams)
        .find((params) => params.get("sr") === "2056")!;
      // the view of the map, and half as much again on every side
      const [west, south, east, north] = nearby.get("bbox")!.split(",").map(Number);
      expect(east - west).toBeGreaterThan(11_000);
      expect(east - west).toBeLessThan(13_500);
      expect(north - south).toBeGreaterThan(8_000);
      expect(north - south).toBeLessThan(10_000);
    });

    it("asks for the places of the whole country only when the map is zoomed out", async () => {
      respond([]);
      mocks.zoom.current = 11.9;
      render(<SearchControl />);

      type("Bahnhofstrasse");
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(new URL(fetchMock.mock.calls[0][0]).searchParams.get("sr")).toBe("4326");
    });

    it("asks for the places of the whole country when there is no map", async () => {
      respond([]);
      mocks.map.current = undefined;
      render(<SearchControl />);

      type("Bahnhofstrasse");
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(1);
    });

    it("lists what is near the map before what is not", async () => {
      mocks.zoom.current = 14;
      fetchMock.mockImplementation((url: string) =>
        Promise.resolve({
          ok: true,
          json: () =>
            Promise.resolve({
              features:
                new URL(url).searchParams.get("sr") === "2056"
                  ? [geoAdminResult(2, "Bahnhofstrasse 1 Bern", 7.44, 46.95, { origin: "address" })]
                  : [
                      geoAdminResult(1, "Bahnhofstrasse 1 Zürich", 8.54, 47.37, {
                        origin: "address",
                      }),
                    ],
            }),
        }),
      );
      render(<SearchControl />);

      type("Bahnhofstrasse");
      await settle();

      expect(options().map((o) => o.textContent)).toEqual([
        "Bahnhofstrasse 1 Bern",
        "Bahnhofstrasse 1 Zürich",
      ]);
      // Enter takes the first: the one near the map
      press("Enter");
      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [7.44, 46.95] }));
    });

    it("lists what is found of the whole country when the search near the map fails", async () => {
      mocks.zoom.current = 14;
      fetchMock.mockImplementation((url: string) =>
        new URL(url).searchParams.get("sr") === "2056"
          ? Promise.reject(new Error("offline"))
          : Promise.resolve({
              ok: true,
              json: () =>
                Promise.resolve({
                  features: [geoAdminResult(1, "Bahnhofstrasse 1 Zürich", 8.54, 47.37)],
                }),
            }),
      );
      render(<SearchControl />);

      type("Bahnhofstrasse");
      await settle();

      expect(options()).toHaveLength(1);
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("asks with the first ten words of what is typed", async () => {
      respond([]);
      render(<SearchControl />);

      type("eins zwei drei vier fünf sechs sieben acht neun zehn elf");
      await settle();

      expect(new URL(fetchMock.mock.calls[0][0]).searchParams.get("searchText")).toBe(
        "eins zwei drei vier fünf sechs sieben acht neun zehn",
      );
    });

    it("does not search for less than two characters", async () => {
      respond([]);
      render(<SearchControl />);

      type("B");
      await settle();

      expect(fetchMock).not.toHaveBeenCalled();
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("searches once for typing that goes on", async () => {
      respond([]);
      render(<SearchControl />);

      type("Be");
      await act(() => vi.advanceTimersByTimeAsync(200));
      type("Ber");
      await act(() => vi.advanceTimersByTimeAsync(200));
      type("Bern");
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(new URL(fetchMock.mock.calls[0][0]).searchParams.get("searchText")).toBe("Bern");
    });

    it("calls off the search that is waiting, and the answer awaited, when the input is emptied", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);
      type("Bern");
      await settle();
      expect(options()).toHaveLength(1);

      type("Berne");
      type("");
      await settle();

      // the old results go at once, and nothing is asked for an empty input
      expect(options()).toHaveLength(0);
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
  });

  describe("results", () => {
    it("lists the results with their labels formatted", async () => {
      respond([
        geoAdminResult(1, "<i>Kanton</i> <b>Bern</b> (BE)", 7.44, 46.95),
        geoAdminResult(2, "Bernex (GE)", 6.07, 46.17),
      ]);
      render(<SearchControl />);

      type("Bern");
      await settle();

      expect(screen.getByText("Bern", { selector: "b" })).toBeInTheDocument();
      expect(screen.getByText("Kanton", { selector: "i" })).toBeInTheDocument();
      expect(screen.getByText("Bernex (GE)")).toBeInTheDocument();
      expect(options()).toHaveLength(2);
    });

    it("says whether a result is a canton, a municipality or a postcode, which the service does not", async () => {
      respond([
        geoAdminResult(1, "<b>Bern (BE)</b>", 7.44, 46.95, { origin: "gg25" }),
        geoAdminResult(2, "<b>Bern</b>", 7.64, 46.82, { origin: "kantone" }),
        geoAdminResult(3, "<i>Ort</i> <b>Bern</b> (BE)", 7.44, 46.95, { origin: "gazetteer" }),
        geoAdminResult(4, "<b>3011</b> - Bern", 7.44, 46.95, { origin: "zipcode" }),
      ]);
      render(<SearchControl />);

      type("Bern");
      await settle();

      const [municipality, canton, place, postcode] = options();
      expect(municipality).toHaveTextContent("mapSearch.kind.gg25 Bern (BE)");
      expect(canton).toHaveTextContent("mapSearch.kind.kantone Bern");
      // a place already says what it is
      expect(place).toHaveTextContent(/^Ort Bern \(BE\)$/);
      expect(postcode).toHaveTextContent("mapSearch.kind.zipcode 3011 - Bern");
    });

    it("names the pin after the canton with its kind, too", async () => {
      respond([geoAdminResult(2, "<b>Aargau</b>", 8.21, 47.38, { origin: "kantone" })]);
      render(<SearchControl />);
      type("Aargau");
      await settle();

      fireEvent.click(options()[0]);

      expect(screen.getByTitle("mapSearch.kind.kantone Aargau")).toBeInTheDocument();
    });

    it("keeps one space where the service breaks a line inside a tag", async () => {
      respond([geoAdminResult(1, "<b>Thun\n</b> (BE) - Heimberg", 7.62, 46.75)]);
      render(<SearchControl />);

      type("Thun");
      await settle();

      expect(options()[0]).toHaveTextContent(/^Thun \(BE\) - Heimberg$/);
    });

    it("lists a place the service lists twice only once", async () => {
      respond([
        geoAdminResult(1, "<b>Thun\n</b> (BE)", 7.62, 46.75),
        geoAdminResult(2, "<b>Thun</b> (BE)", 7.62, 46.75),
        geoAdminResult(3, "<b>Thun</b> (BE)", 7.7, 46.7),
      ]);
      render(<SearchControl />);

      type("Thun");
      await settle();

      expect(options()).toHaveLength(2);
    });

    it("lists places whose ids are the same under different origins", async () => {
      respond([
        geoAdminResult(1, "Bern (Adresse)", 7.44, 46.95, { origin: "address" }),
        geoAdminResult(1, "Bern (Parzelle)", 7.45, 46.96, { origin: "parcel" }),
      ]);
      const error = vi.spyOn(console, "error").mockImplementation(() => {});
      render(<SearchControl />);

      type("Bern");
      await settle();

      expect(options()).toHaveLength(2);
      // React warns about duplicate keys
      expect(error).not.toHaveBeenCalled();
    });

    it("skips what has no usable position or label", async () => {
      respond([
        { id: 1, properties: { label: "No position" } },
        { id: 2, properties: { label: "Off the globe", lon: 400, lat: 46 } },
        { id: 3, properties: { lon: 7, lat: 46 } },
        { id: 4, properties: { label: "<b></b>", lon: 7, lat: 46 } },
        geoAdminResult(5, "Bern (BE)", 7.44, 46.95),
      ]);
      render(<SearchControl />);

      type("Bern");
      await settle();

      expect(options()).toHaveLength(1);
    });

    it("says so when nothing was found", async () => {
      respond([]);
      render(<SearchControl />);

      type("Xyzzy");
      await settle();

      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.noResults");
    });

    it("says that it is searching while the answer is awaited", async () => {
      fetchMock.mockReturnValue(new Promise(() => {}));
      render(<SearchControl />);

      type("Bern");
      await settle();

      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.searching");
      expect(input()).toHaveAttribute("aria-busy", "true");
    });
  });

  describe("failures", () => {
    it.each([
      ["is unreachable", () => fetchMock.mockRejectedValue(new Error("offline"))],
      [
        "answers with an error status",
        () =>
          fetchMock.mockResolvedValue({ ok: false, status: 503, json: () => Promise.resolve({}) }),
      ],
      [
        "answers with something that is not a list of places",
        () =>
          fetchMock.mockResolvedValue({ ok: true, json: () => Promise.resolve({ error: "x" }) }),
      ],
      [
        "answers with something that is not JSON",
        () =>
          fetchMock.mockResolvedValue({
            ok: true,
            json: () => Promise.reject(new SyntaxError("x")),
          }),
      ],
    ])("tells the user when the search service %s", async (_name, arrange) => {
      arrange();
      render(<SearchControl />);

      type("Bern");
      await settle();

      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.error");
      expect(options()).toHaveLength(0);
    });

    it("recovers with the next search", async () => {
      fetchMock.mockRejectedValueOnce(new Error("offline"));
      render(<SearchControl />);
      type("Bern");
      await settle();
      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.error");

      respond([geoAdminResult(1, "Bernex (GE)", 6.07, 46.17)]);
      type("Bernex");
      await settle();

      expect(screen.queryByRole("status")).not.toBeInTheDocument();
      expect(options()).toHaveLength(1);
    });
  });

  describe("requests that overlap", () => {
    /** An answer that is given when the test says so. */
    const pending = () => {
      let resolve!: (features: unknown[]) => void;
      const promise = new Promise((done) => {
        resolve = (features) => done({ ok: true, json: () => Promise.resolve({ features }) });
      });

      return { promise, resolve };
    };

    it("ignores the late answer to an earlier search", async () => {
      const first = pending();
      const second = pending();
      fetchMock.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
      render(<SearchControl />);

      type("Bern");
      await settle();
      type("Basel");
      await settle();
      await act(async () => {
        second.resolve([geoAdminResult(2, "Basel (BS)", 7.59, 47.56)]);
      });
      await act(async () => {
        first.resolve([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      });

      expect(options().map((o) => o.textContent)).toEqual(["Basel (BS)"]);
    });

    it("aborts the earlier request when the next is made", async () => {
      fetchMock.mockReturnValue(new Promise(() => {}));
      render(<SearchControl />);

      type("Bern");
      await settle();
      const earlier = fetchMock.mock.calls[0][1].signal as AbortSignal;
      expect(earlier.aborted).toBe(false);
      type("Basel");
      await settle();

      expect(earlier.aborted).toBe(true);
      expect((fetchMock.mock.calls[1][1].signal as AbortSignal).aborted).toBe(false);
    });

    it("aborts the request and does not search when the control goes away", async () => {
      fetchMock.mockReturnValue(new Promise(() => {}));
      const { unmount } = render(<SearchControl />);
      type("Bern");
      await settle();
      const signal = fetchMock.mock.calls[0][1].signal as AbortSignal;
      type("Basel");

      unmount();
      await settle();

      expect(signal.aborted).toBe(true);
      // the search the typing had scheduled is called off, too
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
  });

  describe("choosing", () => {
    it("flies to a chosen result and clears the search", async () => {
      respond([geoAdminResult(2, "Bernex (GE)", 6.07, 46.17)]);
      render(<SearchControl />);
      type("Bern");
      await settle();

      fireEvent.click(screen.getByText("Bernex (GE)"));

      expect(mocks.flyTo).toHaveBeenCalledWith({
        center: [6.07, 46.17],
        zoom: 17,
        animate: true,
        duration: 2500,
      });
      expect(screen.queryByText("Bernex (GE)")).not.toBeInTheDocument();
      expect(input()).toHaveValue("");
    });

    it("frames a place that has an extent, instead of flying to its centre", async () => {
      respond([geoAdminResult(1, "Thunersee", 7.72, 46.69, { bbox: [7.62, 46.65, 7.83, 46.75] })]);
      render(<SearchControl />);
      type("Thunersee");
      await settle();

      fireEvent.click(screen.getByText("Thunersee"));

      expect(mocks.fitBounds).toHaveBeenCalledWith(
        [
          [7.62, 46.65],
          [7.83, 46.75],
        ],
        // a small place is not zoomed in on beyond the street level
        { padding: 40, maxZoom: 17, animate: true, duration: 2500 },
      );
      expect(mocks.flyTo).not.toHaveBeenCalled();
    });

    it.each([
      ["a point", [7.44, 46.95, 7.44, 46.95]],
      ["a few metres", [7.44, 46.95, 7.44003, 46.95003]],
      ["upside down", [7.5, 47, 7.4, 46.9]],
      ["not numbers", ["a", "b", "c", "d"]],
      ["too short", [7.4, 46.9]],
    ])("flies to the centre of a place whose extent is %s", async (_name, bbox) => {
      respond([geoAdminResult(1, "Bundesplatz 1", 7.44, 46.95, { bbox: bbox as number[] })]);
      render(<SearchControl />);
      type("Bundesplatz");
      await settle();

      fireEvent.click(screen.getByText("Bundesplatz 1"));

      expect(mocks.fitBounds).not.toHaveBeenCalled();
      expect(mocks.flyTo).toHaveBeenCalledTimes(1);
    });

    it("puts a marker where the map was taken, named after the place, until it is clicked", async () => {
      respond([geoAdminResult(2, "<b>Bernex</b> (GE)", 6.07, 46.17)]);
      render(<SearchControl />);
      expect(screen.queryByTestId("marker")).not.toBeInTheDocument();

      type("Bern");
      await settle();
      // nothing yet: only a result that was chosen takes the map somewhere
      expect(screen.queryByTestId("marker")).not.toBeInTheDocument();

      fireEvent.click(screen.getByText("Bernex"));
      const marker = screen.getByTestId("marker");
      expect(marker).toHaveAttribute("data-lng", "6.07");
      expect(marker).toHaveAttribute("data-lat", "46.17");
      expect(screen.getByTitle("Bernex (GE)")).toBeInTheDocument();

      fireEvent.click(screen.getByRole("button", { name: "close" }));
      expect(screen.queryByTestId("marker")).not.toBeInTheDocument();
    });

    it("moves the marker to the next place that is chosen", async () => {
      fetchMock
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ features: [geoAdminResult(1, "Bern (BE)", 7.44, 46.95)] }),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ features: [geoAdminResult(2, "Basel (BS)", 7.59, 47.56)] }),
        });
      render(<SearchControl />);

      type("Bern");
      await settle();
      fireEvent.click(screen.getByText("Bern (BE)"));
      type("Basel");
      await settle();
      fireEvent.click(screen.getByText("Basel (BS)"));

      expect(screen.getAllByTestId("marker")).toHaveLength(1);
      expect(screen.getByTestId("marker")).toHaveAttribute("data-lng", "7.59");
    });

    it.each([
      ["markup", "<b>Bern</b> (BE) <i>Kanton</i>", "Bern (BE) Kanton"],
      ["entities", "Bern &amp; Umgebung", "Bern & Umgebung"],
      ["a script", "Bern<script>alert(1)</script>", "Bern"],
      ["a style", "Bern<style>body{display:none}</style>", "Bern"],
      ["an attribute that runs code", '<img src=x onerror="alert(1)">Bern', "Bern"],
      ["a link that runs code", '<a href="javascript:alert(1)">Bern</a>', "Bern"],
    ])(
      "names the pin after the place as text, with %s in the label",
      async (_name, label, title) => {
        respond([geoAdminResult(2, label, 6.07, 46.17)]);
        const { container } = render(<SearchControl />);
        type("Bern");
        await settle();

        // the label is rendered by the list, and nothing but its emphasis becomes part of the page
        expect(container.querySelector("script, style, img, a")).toBeNull();
        expect(container.querySelector("[onerror]")).toBeNull();
        fireEvent.click(options()[0]);

        const pin = screen.getByTestId("marker").querySelector("button")!;
        expect(pin.getAttribute("title")).toBe(title);
      },
    );

    it("does not search again after a result was chosen, for what had been typed before", async () => {
      respond([geoAdminResult(2, "Bernex (GE)", 6.07, 46.17)]);
      render(<SearchControl />);
      type("Bern");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      await settle();

      // once for Enter, which took the first place: not again for the typing that was waiting
      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(screen.queryByText("Bernex (GE)")).not.toBeInTheDocument();
    });
  });

  describe("when the user has gone elsewhere", () => {
    const blur = () => act(() => input().blur());

    it("does not open the list for an answer that comes after the user left the control", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);

      type("Bern");
      blur();
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("shows what arrived meanwhile when the user comes back", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);
      type("Bern");
      blur();
      await settle();

      act(() => input().focus());

      expect(options()).toHaveLength(1);
    });

    it("does not open the failure of a search for a user who left the control", async () => {
      fetchMock.mockRejectedValue(new Error("offline"));
      render(<SearchControl />);

      type("Bern");
      blur();
      await settle();

      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("does not search again, or open a list, for the typing that was waiting, when the user left", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);

      type("Bern");
      await act(() => vi.advanceTimersByTimeAsync(DEBOUNCE_MS - 100));
      blur();
      await settle();

      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    });
  });

  describe("keyboard", () => {
    const resultsFor = async () => {
      respond([
        geoAdminResult(1, "Bern (BE)", 7.44, 46.95),
        geoAdminResult(2, "Bernex (GE)", 6.07, 46.17),
        geoAdminResult(3, "Berneck (SG)", 9.6, 47.4),
      ]);
      render(<SearchControl />);
      type("Bern");
      await settle();
    };

    it("is a combobox with a name and a hint", () => {
      render(<SearchControl />);

      expect(input()).toHaveAccessibleName("mapSearch.label");
      expect(input()).toHaveAttribute("placeholder", "mapSearch.placeholder");
      expect(input()).toHaveAttribute("aria-expanded", "false");
    });

    it("lists the results as options of a listbox the input controls", async () => {
      await resultsFor();

      const list = screen.getByRole("listbox");
      expect(input()).toHaveAttribute("aria-expanded", "true");
      expect(input()).toHaveAttribute("aria-controls", list.id);
      expect(list).toContainElement(options()[0]);
    });

    it("moves through the results with the arrow keys, round the ends", async () => {
      await resultsFor();
      const selected = () => options().findIndex((o) => o.getAttribute("aria-selected") === "true");
      expect(selected()).toBe(-1);

      press("ArrowDown");
      expect(selected()).toBe(0);
      expect(input()).toHaveAttribute("aria-activedescendant", options()[0].id);
      press("ArrowDown");
      press("ArrowDown");
      expect(selected()).toBe(2);
      press("ArrowDown");
      expect(selected()).toBe(0);
      press("ArrowUp");
      expect(selected()).toBe(2);
    });

    it("starts from the last result with the up arrow", async () => {
      await resultsFor();

      press("ArrowUp");

      expect(options()[2]).toHaveAttribute("aria-selected", "true");
    });

    it("chooses the result that is marked with Enter", async () => {
      await resultsFor();

      press("ArrowDown");
      press("ArrowDown");
      press("Enter");

      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [6.07, 46.17] }));
    });

    it("chooses the first result with Enter when none is marked", async () => {
      await resultsFor();

      press("Enter");

      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [7.44, 46.95] }));
      expect(fetchMock).toHaveBeenCalledTimes(1);
    });

    it("asks at once with Enter, before the pause, and takes the first place of the answer", async () => {
      respond([
        geoAdminResult(1, "Bern (BE)", 7.44, 46.95),
        geoAdminResult(2, "Bernex (GE)", 6.07, 46.17),
      ]);
      render(<SearchControl />);

      type("Bern");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [7.44, 46.95] }));
      expect(input()).toHaveValue("");
    });

    it("does not take the first of the results of what was typed before", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);
      type("Bern");
      await settle();
      expect(options()).toHaveLength(1);

      // typing goes on; the list still shows what was found for "Bern"
      respond([geoAdminResult(2, "Berneck (SG)", 9.6, 47.4)]);
      type("Berneck");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      expect(fetchMock).toHaveBeenCalledTimes(2);
      expect(mocks.flyTo).toHaveBeenCalledTimes(1);
      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [9.6, 47.4] }));
    });

    it("does nothing with Enter for less than two characters", async () => {
      respond([]);
      render(<SearchControl />);

      type("B");
      press("Enter");
      await settle();

      expect(fetchMock).not.toHaveBeenCalled();
      expect(mocks.flyTo).not.toHaveBeenCalled();
    });

    it("says so with Enter when the first search finds nothing, and flies nowhere", async () => {
      respond([]);
      render(<SearchControl />);

      type("Xyzzy");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.noResults");
      expect(mocks.flyTo).not.toHaveBeenCalled();
    });

    it("closes the list with Escape and opens it again when the input is focused", async () => {
      await resultsFor();

      press("Escape");
      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
      expect(input()).toHaveValue("Bern");

      fireEvent.focus(input());
      expect(screen.getByRole("listbox")).toBeInTheDocument();
    });

    it("calls off the search that is waiting when the list is dismissed", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);

      type("Bern");
      press("Escape");
      await settle();

      expect(fetchMock).not.toHaveBeenCalled();
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("calls off the search that is under way when the list is dismissed", async () => {
      let answer!: (features: unknown[]) => void;
      fetchMock.mockReturnValue(
        new Promise((resolve) => {
          answer = (features) => resolve({ ok: true, json: () => Promise.resolve({ features }) });
        }),
      );
      render(<SearchControl />);
      type("Bern");
      await settle();
      expect(screen.getByRole("status")).toHaveTextContent("mapSearch.searching");
      const signal = fetchMock.mock.calls[0][1].signal as AbortSignal;

      press("Escape");
      // nothing is loading any more, and the answer that comes after is not for anybody
      expect(signal.aborted).toBe(true);
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
      expect(input()).toHaveAttribute("aria-busy", "false");
      await act(async () => answer([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]));

      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    });

    it("does not take the first place of a search that Escape called off", async () => {
      let answer!: (features: unknown[]) => void;
      fetchMock.mockReturnValue(
        new Promise((resolve) => {
          answer = (features) => resolve({ ok: true, json: () => Promise.resolve({ features }) });
        }),
      );
      render(<SearchControl />);
      type("Bern");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      press("Escape");
      await act(async () => answer([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]));

      expect(mocks.flyTo).not.toHaveBeenCalled();
      expect(input()).toHaveValue("Bern");
    });

    it("does not leave the list shown for the text before when the typing it replaced is dismissed", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);
      type("Bern");
      await settle();
      expect(options()).toHaveLength(1);

      type("Berneck");
      press("Escape");
      await settle();
      act(() => input().focus());

      // what was found for "Bern" is not what "Berneck" is, and the search for it was called off
      expect(fetchMock).toHaveBeenCalledTimes(1);
      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    });

    it("does not choose a result of the text before with Enter, whichever is marked", async () => {
      respond([
        geoAdminResult(1, "Bern (BE)", 7.44, 46.95),
        geoAdminResult(2, "Bernex (GE)", 6.07, 46.17),
      ]);
      render(<SearchControl />);
      type("Bern");
      await settle();
      press("ArrowDown");
      expect(options()[0]).toHaveAttribute("aria-selected", "true");

      // typing goes on; the old list stays until the answer for "Berneck" is there
      respond([geoAdminResult(3, "Berneck (SG)", 9.6, 47.4)]);
      type("Berneck");
      press("ArrowDown");
      press("Enter");
      await act(() => vi.advanceTimersByTimeAsync(0));

      expect(mocks.flyTo).toHaveBeenCalledTimes(1);
      expect(mocks.flyTo).toHaveBeenCalledWith(expect.objectContaining({ center: [9.6, 47.4] }));
    });

    it("does not mark a result of the text before with the arrow keys", async () => {
      respond([geoAdminResult(1, "Bern (BE)", 7.44, 46.95)]);
      render(<SearchControl />);
      type("Bern");
      await settle();

      type("Berneck");
      press("ArrowDown");

      expect(options()[0]).toHaveAttribute("aria-selected", "false");
      expect(input()).not.toHaveAttribute("aria-activedescendant");
    });

    it("closes the list when something else is clicked, the map included", async () => {
      await resultsFor();

      fireEvent.pointerDown(document.body);

      expect(screen.queryByRole("listbox")).not.toBeInTheDocument();
    });

    it("keeps the list when it is the list that is clicked", async () => {
      await resultsFor();

      fireEvent.pointerDown(screen.getByRole("listbox"));

      expect(screen.getByRole("listbox")).toBeInTheDocument();
    });
  });

  describe("coordinates", () => {
    it("offers a typed WGS84 coordinate at once, without asking the search service", async () => {
      render(<SearchControl />);

      type("46.97984 6.60757");

      // not even a pause: there is nothing to look up
      expect(fetchMock).not.toHaveBeenCalled();
      expect(options()[0]).toHaveTextContent("WGS 84 (lat/lon) 46.97984, 6.60757");
      await settle();
      expect(fetchMock).not.toHaveBeenCalled();
    });

    it("flies to a typed WGS84 coordinate, latitude first as it is typed", () => {
      render(<SearchControl />);
      type("46.97984 6.60757");

      press("Enter");

      expect(mocks.flyTo).toHaveBeenCalledWith(
        expect.objectContaining({ center: [6.60757, 46.97984], zoom: 17 }),
      );
    });

    it("flies to a typed LV95 coordinate in WGS84, easting first", () => {
      render(<SearchControl />);
      type("2600000 1200000");

      expect(options()[0]).toHaveTextContent("CH1903+ / LV95 2’600’000, 1’200’000");
      fireEvent.click(options()[0]);

      const { center } = mocks.flyTo.mock.calls[0][0];
      // the origin of the Swiss grid is in Bern
      expect(center[0]).toBeCloseTo(7.4386, 3);
      expect(center[1]).toBeCloseTo(46.9511, 3);
    });

    it("reads a typed LV95 coordinate whichever way round it is typed", () => {
      render(<SearchControl />);
      type("1200000 2600000");

      expect(options()[0]).toHaveTextContent("CH1903+ / LV95 2’600’000, 1’200’000");
    });

    it("flies to a typed LV03 coordinate in WGS84", () => {
      render(<SearchControl />);
      type("600000 200000");

      expect(options()[0]).toHaveTextContent("CH1903 / LV03 600’000, 200’000");
      fireEvent.click(options()[0]);

      const { center } = mocks.flyTo.mock.calls[0][0];
      // the same origin of the old grid, which is also in Bern
      expect(center[0]).toBeCloseTo(7.4386, 2);
      expect(center[1]).toBeCloseTo(46.9511, 2);
    });

    it("names the pin after the coordinate", () => {
      render(<SearchControl />);
      type("2600000 1200000");

      fireEvent.click(options()[0]);

      expect(screen.getByTitle("CH1903+ / LV95 2’600’000, 1’200’000")).toBeInTheDocument();
    });

    it("searches for what is typed when it is not a coordinate", async () => {
      respond([]);
      render(<SearchControl />);

      type("Bundesplatz 3");
      await settle();

      expect(fetchMock).toHaveBeenCalledTimes(1);
    });
  });
});
