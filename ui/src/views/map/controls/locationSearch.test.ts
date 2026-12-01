import proj4 from "proj4";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  coordinateHit,
  hasExtent,
  labelText,
  parseLabel,
  SearchError,
  searchLocations,
} from "./locationSearch";

afterEach(() => vi.unstubAllGlobals());

describe("parseLabel", () => {
  it("keeps the bold name and the italic kind of place", () => {
    expect(parseLabel("<i>See</i> <b>Thunersee</b> (BE)")).toEqual([
      { text: "See", italic: true },
      { text: " " },
      { text: "Thunersee", bold: true },
      { text: " (BE)" },
    ]);
  });

  it("keeps strong and em like b and i", () => {
    expect(parseLabel("<strong>Bern</strong> <em>Kanton</em>")).toEqual([
      { text: "Bern", bold: true },
      { text: " " },
      { text: "Kanton", italic: true },
    ]);
  });

  it("keeps the look of what is nested", () => {
    expect(parseLabel("<b>Bern <i>Stadt</i></b>")).toEqual([
      { text: "Bern ", bold: true },
      { text: "Stadt", bold: true, italic: true },
    ]);
  });

  it("makes runs of white space one space, and puts none at the ends", () => {
    expect(labelText(parseLabel("  <b>Thun\n</b> (BE)\n - Heimberg  "))).toBe(
      "Thun (BE) - Heimberg",
    );
  });

  it("does not double a space where two pieces meet", () => {
    expect(labelText(parseLabel("<b>Thun </b> (BE)"))).toBe("Thun (BE)");
  });

  it("decodes entities", () => {
    expect(labelText(parseLabel("Bern &amp; Umgebung &lt;3"))).toBe("Bern & Umgebung <3");
  });

  it.each([
    ["a script", "Bern<script>alert(1)</script>", "Bern"],
    ["a style", "Bern<style>*{display:none}</style>", "Bern"],
    ["an image", '<img src="https://example.org/t.gif" onerror="alert(1)">Bern', "Bern"],
    ["a link", '<a href="javascript:alert(1)">Bern</a>', "Bern"],
    ["a frame", '<iframe src="https://example.org"></iframe>Bern', "Bern"],
    ["unknown tags", "<blink>Bern</blink> <x-y>Stadt</x-y>", "Bern Stadt"],
  ])("keeps only the text of %s", (_name, label, text) => {
    const parts = parseLabel(label);

    expect(labelText(parts)).toBe(text);
    // the parts are plain data: nothing but text and the two looks
    for (const part of parts) {
      expect(Object.keys(part).every((key) => ["text", "bold", "italic"].includes(key))).toBe(true);
    }
  });

  it("gives nothing for a label without text", () => {
    expect(parseLabel("")).toEqual([]);
    expect(parseLabel("<b></b> <i> </i>")).toEqual([]);
  });
});

describe("hasExtent", () => {
  it("is for a box that is larger than a few metres in either direction", () => {
    expect(hasExtent([7.4, 46.9, 7.5, 47])).toBe(true);
    expect(hasExtent([7.4, 46.9, 7.4005, 46.9])).toBe(true);
    expect(hasExtent([7.4, 46.9, 7.4, 46.9005])).toBe(true);
  });

  it("is not for a point, a speck, or no box", () => {
    expect(hasExtent([7.4, 46.9, 7.4, 46.9])).toBe(false);
    expect(hasExtent([7.4, 46.9, 7.40003, 46.90003])).toBe(false);
    expect(hasExtent(undefined)).toBe(false);
  });
});

describe("searchLocations", () => {
  const answer = (features: unknown, init: { ok?: boolean; status?: number } = {}) => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: init.ok ?? true,
      status: init.status ?? 200,
      json: () => Promise.resolve({ features }),
    });
    vi.stubGlobal("fetch", fetchMock);

    return fetchMock;
  };

  // The shape of what the service answers with `sr=4326`, shortened.
  const thun = {
    id: 1,
    bbox: [7.587376, 46.731466, 7.644077, 46.77113],
    geometry: { type: "Point", coordinates: [7.6176, 46.751] },
    properties: {
      label: "<b>Thun\n</b> (BE) - Heimberg,Thun",
      origin: "gazetteer",
      lat: 46.75103759765625,
      lon: 7.617629528045654,
      zoomlevel: 9,
    },
  };

  it("gives the places with their position, extent and label", async () => {
    answer([thun]);

    const [hit] = await searchLocations("Thun");

    expect(hit).toMatchObject({
      lon: 7.617629528045654,
      lat: 46.75103759765625,
      bounds: [7.587376, 46.731466, 7.644077, 46.77113],
    });
    expect(labelText(hit.label)).toBe("Thun (BE) - Heimberg,Thun");
  });

  const searchParamsOf = (fetchMock: ReturnType<typeof vi.fn>, call = 0) =>
    new URL(fetchMock.mock.calls[call][0]).searchParams;

  it("asks the documented endpoint for places in degrees", async () => {
    const fetchMock = answer([]);

    await searchLocations("Thun");

    const url = new URL(fetchMock.mock.calls[0][0]);
    expect(url.origin + url.pathname).toBe(
      "https://api3.geo.admin.ch/rest/services/ech/SearchServer",
    );
    expect(Object.fromEntries(url.searchParams)).toEqual({
      searchText: "Thun",
      type: "locations",
      geometryFormat: "geojson",
      origins: "zipcode,address,gazetteer,kantone,gg25",
      sr: "4326",
      limit: "10",
    });
  });

  it("asks for the postcodes, cantons ('kantone', as the service names them) and municipalities, but not the parcels", async () => {
    const fetchMock = answer([]);

    await searchLocations("3011");

    const origins = searchParamsOf(fetchMock).get("origins")!.split(",");
    expect(origins).toEqual(expect.arrayContaining(["zipcode", "kantone", "gg25"]));
    // a parcel is found by its number: "3011" would bring up one in every municipality
    expect(origins).not.toContain("parcel");
    expect(origins).not.toContain("cantons");
  });

  it("asks with the first ten words of a longer text, which the service would refuse", async () => {
    const fetchMock = answer([]);

    await searchLocations("  eins zwei drei vier fünf sechs sieben acht neun zehn elf zwölf  ");

    expect(searchParamsOf(fetchMock).get("searchText")).toBe(
      "eins zwei drei vier fünf sechs sieben acht neun zehn",
    );
  });

  it("tells where a place was found", async () => {
    answer([
      { ...thun, properties: { ...thun.properties, origin: "gg25", label: "<b>Thun (BE)</b>" } },
    ]);

    const [hit] = await searchLocations("Thun");

    expect(hit.origin).toBe("gg25");
    expect(labelText(hit.label)).toBe("Thun (BE)");
  });

  it("gives the request a signal that is not aborted while it is under way", async () => {
    let abortedDuringRequest: boolean | undefined;
    vi.stubGlobal(
      "fetch",
      vi.fn((_url: string, init: { signal: AbortSignal }) => {
        abortedDuringRequest = init.signal.aborted;
        return Promise.resolve({ ok: true, json: () => Promise.resolve({ features: [] }) });
      }),
    );

    await searchLocations("Thun", { signal: new AbortController().signal });

    expect(abortedDuringRequest).toBe(false);
  });

  it("calls the request off when the caller's signal is aborted while it is under way", async () => {
    let signal!: AbortSignal;
    vi.stubGlobal(
      "fetch",
      vi.fn((_url: string, init: { signal: AbortSignal }) => {
        signal = init.signal;
        return new Promise(() => {});
      }),
    );
    const caller = new AbortController();

    void searchLocations("Thun", { signal: caller.signal }).catch(() => {});
    expect(signal.aborted).toBe(false);
    caller.abort();

    expect(signal.aborted).toBe(true);
  });

  it("does not start a request for a signal that is aborted already", async () => {
    const fetchMock = answer([]);
    const caller = new AbortController();
    caller.abort();

    await searchLocations("Thun", { signal: caller.signal }).catch(() => {});

    expect(fetchMock.mock.calls[0][1].signal.aborted).toBe(true);
  });

  it("gives no bounds for a place whose box is not one", async () => {
    answer([{ ...thun, bbox: [8, 47, 7, 46] }]);

    expect((await searchLocations("Thun"))[0].bounds).toBeUndefined();
  });

  it("rejects with a SearchError for an error status", async () => {
    answer([], { ok: false, status: 500 });

    await expect(searchLocations("Thun")).rejects.toThrow(SearchError);
  });

  it.each([[undefined], [null], ["places"], [{}]])(
    "rejects with a SearchError for features that are %j",
    async (features) => {
      answer(features);

      await expect(searchLocations("Thun")).rejects.toThrow(SearchError);
    },
  );

  it("rejects with a SearchError when the service cannot be reached", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));

    await expect(searchLocations("Thun")).rejects.toThrow(SearchError);
  });

  it("rejects with the abort when it is aborted, not with a SearchError", async () => {
    const controller = new AbortController();
    vi.stubGlobal(
      "fetch",
      vi.fn(() => {
        controller.abort();
        return Promise.reject(controller.signal.reason);
      }),
    );

    const error = await searchLocations("Thun", { signal: controller.signal }).catch((e) => e);

    expect(error).not.toBeInstanceOf(SearchError);
    expect(controller.signal.aborted).toBe(true);
  });
});

describe("searchLocations near the map", () => {
  const place = (id: number, label: string, lon: number, lat: number, bbox?: number[]) => ({
    id,
    bbox,
    properties: { label, lon, lat, origin: "address" },
  });

  /** The places of the whole country, and those near the map: the two requests are told apart by their projection. */
  const service = (everywhere: unknown[] | Error, nearby: unknown[] | Error) => {
    const fetchMock = vi.fn((url: string) => {
      const answers = new URL(url).searchParams.get("sr") === "2056" ? nearby : everywhere;
      return answers instanceof Error
        ? Promise.reject(answers)
        : Promise.resolve({ ok: true, json: () => Promise.resolve({ features: answers }) });
    });
    vi.stubGlobal("fetch", fetchMock);

    return fetchMock;
  };

  // What the map of Bern shows, in degrees.
  const NEAR: [number, number, number, number] = [7.4, 46.93, 7.47, 46.97];

  it("does not ask for the places near the map when it is not told where the map is", async () => {
    const fetchMock = service([], []);

    await searchLocations("Bahnhofstrasse");

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("asks for a few places in a box in LV95, nearest first, and for those of the whole country", async () => {
    const fetchMock = service([], []);

    await searchLocations("Bahnhofstrasse", { near: NEAR });

    expect(fetchMock).toHaveBeenCalledTimes(2);
    const calls = fetchMock.mock.calls.map(([url]) => new URL(url).searchParams);
    const everywhere = calls.find((p) => p.get("sr") === "4326")!;
    const nearby = calls.find((p) => p.get("sr") === "2056")!;
    expect(everywhere.has("bbox")).toBe(false);
    expect(everywhere.get("limit")).toBe("10");
    expect(nearby.get("limit")).toBe("4");
    expect(nearby.get("sortbbox")).toBe("true");
    // an area that has the map inside it is near any map: only what is somewhere in particular
    expect(nearby.get("origins")).toBe("address,gazetteer");
    expect(everywhere.get("origins")).toBe("zipcode,address,gazetteer,kantone,gg25");
    // the south west and the north east of Bern's map, in the Swiss grid
    const [west, south, east, north] = nearby.get("bbox")!.split(",").map(Number);
    expect(west).toBeGreaterThan(2_590_000);
    expect(east).toBeGreaterThan(west);
    expect(south).toBeGreaterThan(1_190_000);
    expect(north).toBeGreaterThan(south);
    expect(west).toBeLessThan(2_600_000);
    expect(north).toBeLessThan(1_210_000);
  });

  it("lists the places near the map first, then those of the whole country", async () => {
    service(
      [
        place(1, "Bahnhofstrasse 1 Zürich", 8.54, 47.37),
        place(2, "Bahnhofstrasse 2 Zürich", 8.54, 47.37),
      ],
      [place(3, "Bahnhofstrasse 1 Belp", 7.5, 46.89)],
    );

    const hits = await searchLocations("Bahnhofstrasse", { near: NEAR });

    expect(hits.map((h) => labelText(h.label))).toEqual([
      "Bahnhofstrasse 1 Belp",
      "Bahnhofstrasse 1 Zürich",
      "Bahnhofstrasse 2 Zürich",
    ]);
  });

  it("lists a place that is near the map and in the whole country once, in front", async () => {
    const belp = place(3, "Bahnhofstrasse 1 Belp", 7.5, 46.89);
    service([place(1, "Bahnhofstrasse 1 Zürich", 8.54, 47.37), { ...belp, id: 9 }], [belp]);

    const hits = await searchLocations("Bahnhofstrasse", { near: NEAR });

    expect(hits.map((h) => labelText(h.label))).toEqual([
      "Bahnhofstrasse 1 Belp",
      "Bahnhofstrasse 1 Zürich",
    ]);
  });

  it("lists no more than ten places, and gives each its own key even when the ids are the same", async () => {
    service(
      Array.from({ length: 10 }, (_, i) => place(i, `Weg ${i}`, 8 + i / 100, 47)),
      Array.from({ length: 4 }, (_, i) => place(i, `Gasse ${i}`, 7 + i / 100, 46.9)),
    );

    const hits = await searchLocations("Weg", { near: NEAR });

    expect(hits).toHaveLength(10);
    // the four near places, then the first six of the others
    expect(labelText(hits[0].label)).toBe("Gasse 0");
    expect(labelText(hits[9].label)).toBe("Weg 5");
    expect(new Set(hits.map((h) => h.key)).size).toBe(10);
  });

  it("projects the box of a place near the map back to degrees", async () => {
    // a box of a kilometre in LV95, at the origin of the grid in Bern
    service([], [place(1, "Bern", 7.4386, 46.9511, [2_600_000, 1_200_000, 2_601_000, 1_201_000])]);

    const [hit] = await searchLocations("Bern", { near: NEAR });

    const [west, south, east, north] = hit.bounds!;
    expect(west).toBeCloseTo(7.4386, 3);
    expect(south).toBeCloseTo(46.9511, 3);
    // about 1.3 km east, 1.1 km north: a few thousandths of a degree
    expect(east - west).toBeGreaterThan(0.005);
    expect(east - west).toBeLessThan(0.02);
    expect(north - south).toBeGreaterThan(0.005);
    expect(north - south).toBeLessThan(0.02);
  });

  it("still gives the places of the whole country when the search near the map fails", async () => {
    service([place(1, "Bahnhofstrasse 1 Zürich", 8.54, 47.37)], new Error("offline"));

    const hits = await searchLocations("Bahnhofstrasse", { near: NEAR });

    expect(hits).toHaveLength(1);
  });

  it("fails when the search of the whole country fails, whatever was found near the map", async () => {
    service(new Error("offline"), [place(3, "Bahnhofstrasse 1 Belp", 7.5, 46.89)]);

    await expect(searchLocations("Bahnhofstrasse", { near: NEAR })).rejects.toThrow(SearchError);
  });

  it("calls off the search near the map when the search of the whole country fails", async () => {
    const signals: Record<string, AbortSignal> = {};
    vi.stubGlobal(
      "fetch",
      vi.fn((url: string, init: { signal: AbortSignal }) => {
        const isNearby = new URL(url).searchParams.get("sr") === "2056";
        signals[isNearby ? "nearby" : "everywhere"] = init.signal;

        return isNearby
          ? new Promise(() => {})
          : Promise.resolve({ ok: false, status: 503, json: () => Promise.resolve({}) });
      }),
    );

    await expect(searchLocations("Bahnhofstrasse", { near: NEAR })).rejects.toThrow(SearchError);

    expect(signals.nearby.aborted).toBe(true);
  });

  it("calls off both requests when the caller's signal is aborted", async () => {
    const signals: AbortSignal[] = [];
    vi.stubGlobal(
      "fetch",
      vi.fn((_url: string, init: { signal: AbortSignal }) => {
        signals.push(init.signal);
        return new Promise(() => {});
      }),
    );
    const caller = new AbortController();

    void searchLocations("Bahnhofstrasse", { near: NEAR, signal: caller.signal }).catch(() => {});
    expect(signals).toHaveLength(2);
    expect(signals.some((signal) => signal.aborted)).toBe(false);
    caller.abort();

    expect(signals.every((signal) => signal.aborted)).toBe(true);
  });

  it("asks in a box that holds all four corners of the map, as the Swiss grid is turned against north", async () => {
    const fetchMock = service([], []);
    // a wide box: the turn of the grid shows in its corners
    const wide: [number, number, number, number] = [6.0, 46.0, 10.0, 48.0];

    await searchLocations("Bahnhofstrasse", { near: wide });

    const nearby = fetchMock.mock.calls
      .map(([url]) => new URL(url).searchParams)
      .find((p) => p.get("sr") === "2056")!;
    const [west, south, east, north] = nearby.get("bbox")!.split(",").map(Number);
    for (const [lon, lat] of [
      [6.0, 46.0],
      [10.0, 46.0],
      [6.0, 48.0],
      [10.0, 48.0],
    ]) {
      const [x, y] = proj4("EPSG:4326", "EPSG:2056", [lon, lat]);
      // rounded to the metre, so a metre of room
      expect(x).toBeGreaterThanOrEqual(west - 1);
      expect(x).toBeLessThanOrEqual(east + 1);
      expect(y).toBeGreaterThanOrEqual(south - 1);
      expect(y).toBeLessThanOrEqual(north + 1);
    }
  });

  it("rejects when it is aborted, and not with the places near the map", async () => {
    const controller = new AbortController();
    vi.stubGlobal(
      "fetch",
      vi.fn(() => {
        controller.abort();
        return Promise.reject(controller.signal.reason);
      }),
    );

    await expect(
      searchLocations("Bahnhofstrasse", { near: NEAR, signal: controller.signal }),
    ).rejects.not.toBeInstanceOf(SearchError);
  });
});

describe("coordinateHit", () => {
  it("is not for text that is not a coordinate", () => {
    expect(coordinateHit("Bundesplatz 3")).toBeUndefined();
    expect(coordinateHit("")).toBeUndefined();
  });

  it("takes WGS84 as latitude, longitude, and shows it in the order it is typed", () => {
    const hit = coordinateHit("46.97984 6.60757")!;

    expect(hit.lat).toBeCloseTo(46.97984, 6);
    expect(hit.lon).toBeCloseTo(6.60757, 6);
    expect(labelText(hit.label)).toBe("WGS 84 (lat/lon) 46.97984, 6.60757");
  });

  it("reads degrees, minutes and seconds", () => {
    const hit = coordinateHit(`46°58'47.424" 6°36'27.252"`)!;

    expect(hit.lat).toBeCloseTo(46.97984, 5);
    expect(hit.lon).toBeCloseTo(6.60757, 5);
  });

  it("projects LV95, easting first, into WGS84", () => {
    // the origin of the Swiss grid, in Bern
    const hit = coordinateHit("2600000 1200000")!;

    expect(hit.lon).toBeCloseTo(7.4386, 3);
    expect(hit.lat).toBeCloseTo(46.9511, 3);
    expect(labelText(hit.label)).toBe("CH1903+ / LV95 2’600’000, 1’200’000");
  });

  it("projects the same place the same way from LV95 and LV03", () => {
    const lv95 = coordinateHit("2600000 1200000")!;
    const lv03 = coordinateHit("600000 200000")!;

    // the two grids differ by an offset, and a few metres of datum shift
    expect(lv03.lon).toBeCloseTo(lv95.lon, 3);
    expect(lv03.lat).toBeCloseTo(lv95.lat, 3);
  });

  it("projects Web Mercator", () => {
    // Bern: the metric Mercator coordinates of 7.4386 E, 46.9511 N
    const hit = coordinateHit("828000 5933000")!;

    expect(hit).toBeDefined();
    expect(hit.lon).toBeCloseTo(7.44, 1);
    expect(hit.lat).toBeCloseTo(46.95, 1);
  });

  it("has the thousands of metric coordinates marked, and none of their decimals", () => {
    const hit = coordinateHit("2'600'000.4 1'200'000.6")!;

    expect(labelText(hit.label)).toBe("CH1903+ / LV95 2’600’000, 1’200’001");
  });

  it("has a key of its own", () => {
    expect(coordinateHit("2600000 1200000")!.key).not.toBe(coordinateHit("2600001 1200000")!.key);
  });
});
