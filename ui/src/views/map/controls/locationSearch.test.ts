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

  it("asks for the cantons ('kantone', the name the service has for them) and the municipalities", async () => {
    const fetchMock = answer([]);

    await searchLocations("Aargau");

    expect(new URL(fetchMock.mock.calls[0][0]).searchParams.get("origins")).toBe(
      "address,gazetteer,parcel,kantone,gg25",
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

  it("passes the signal on, and the language the service has", async () => {
    const fetchMock = answer([]);
    const signal = new AbortController().signal;

    await searchLocations("Thun", { signal, language: "it" });

    expect(fetchMock.mock.calls[0][1]).toEqual({ signal });
    expect(new URL(fetchMock.mock.calls[0][0]).searchParams.get("lang")).toBe("it");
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
