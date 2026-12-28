import { describe, expect, it, vi } from "vitest";
import { imagesOf, outputs } from "./icons.ts";
import {
  fontNames,
  type Config,
  type Json,
  type Layer,
  type StyleConfig,
  type StyleJson,
  replaceIn,
  strings,
  transformStyle,
} from "./transform.ts";

const FRUTIGER_BOLD = "Frutiger Neue Condensed Bold";

const upstream = (): StyleJson => ({
  name: "lightbasemap_v1.19.0",
  glyphs: "https://vectortiles.geo.admin.ch/fonts/{fontstack}/{range}.pbf",
  sprite: "https://vectortiles.geo.admin.ch/styles/x/sprite/sprite",
  sources: {
    "relief_v1.0.0": {
      type: "vector",
      url: "https://vectortiles.geo.admin.ch/tiles/ch.swisstopo.relief.vt/v1.0.0/tiles.json",
    },
    "base_v1.0.0": {
      type: "vector",
      url: "https://vectortiles.geo.admin.ch/tiles/ch.swisstopo.base.vt/v1.0.0/tiles.json",
    },
    swissimage: { type: "raster", tiles: ["https://wmts.geo.admin.ch/{z}/{x}/{y}.jpeg"] },
  },
  layers: [
    { id: "background", type: "background" },
    { id: "hillshade", type: "hillshade", source: "relief_v1.0.0" },
    {
      id: "road",
      type: "line",
      source: "base_v1.0.0",
      paint: { "line-color": ["interpolate", ["linear"], ["zoom"], 7, "red", 15, "darkred"] },
    },
    {
      id: "label",
      type: "symbol",
      source: "base_v1.0.0",
      layout: { "text-font": [FRUTIGER_BOLD], "icon-image": "square_red" },
      paint: { "text-color": ["match", ["get", "class"], ["rail", "cable_car"], "red", "black"] },
    },
    { id: "poi_rank2", type: "symbol", source: "base_v1.0.0" },
  ],
});

const config = (overrides: Partial<StyleConfig> = {}): { style: StyleConfig; config: Config } => {
  const style: StyleConfig = {
    output: "light.json",
    upstream: "ch.swisstopo.lightbasemap.vt",
    sprite: "/map/sprites/basemap",
    fonts: { map: { [FRUTIGER_BOLD]: "B612 Bold", "Frutiger Neue Italic": "B612 Italic" } },
    ...overrides,
  };

  return {
    style,
    config: {
      upstreamVersion: "v1.26.0",
      glyphs: "/map/fonts/{fontstack}/{range}.pbf",
      tiles: { from: "https://vectortiles.geo.admin.ch/tiles/", to: "/api/v2/tiles/" },
      fonts: { allowed: ["B612 Regular", "B612 Bold", "B612 Italic", "B612 Bold Italic"] },
      styles: { light: style },
    },
  };
};

const run = (overrides: Partial<StyleConfig> = {}, source: StyleJson = upstream()) => {
  const { style, config: all } = config(overrides);

  return transformStyle(source, style, all);
};
const layer = (style: StyleJson, id: string): Layer => style.layers.find((l) => l.id === id)!;

describe("transformStyle", () => {
  it("does not change the style it is given", () => {
    const source = upstream();
    const before = JSON.stringify(source);

    run(
      { removeLayers: ["road"], layers: { label: { set: { "layout.icon-image": "x" } } } },
      source,
    );

    expect(JSON.stringify(source)).toBe(before);
  });

  it("serves the glyphs and sprite from here", () => {
    const result = run();

    expect(result.glyphs).toBe("/map/fonts/{fontstack}/{range}.pbf");
    expect(result.sprite).toEqual([{ id: "default", url: "/map/sprites/basemap" }]);
  });

  it("takes the vector tiles from our server, and leaves other sources as they are", () => {
    const result = run();

    expect(result.sources["base_v1.0.0"].url).toBe(
      "/api/v2/tiles/ch.swisstopo.base.vt/v1.0.0/tiles.json",
    );
    expect(result.sources["relief_v1.0.0"].url).toBe(
      "/api/v2/tiles/ch.swisstopo.relief.vt/v1.0.0/tiles.json",
    );
    expect(result.sources.swissimage).toEqual(upstream().sources.swissimage);
  });

  it("renames a source, and the layers that use it", () => {
    const result = run({ sourceRenames: { "relief_v1.0.0": "terrain_v1.0.0" } });

    expect(Object.keys(result.sources)).toEqual(["terrain_v1.0.0", "base_v1.0.0", "swissimage"]);
    expect(layer(result, "hillshade").source).toBe("terrain_v1.0.0");
  });

  describe("fonts", () => {
    it("replaces the fonts of a plain list", () => {
      expect(layer(run(), "label").layout?.["text-font"]).toEqual(["B612 Bold"]);
    });

    it("replaces the fonts inside an expression, and nothing else in it", () => {
      const source = upstream();
      layer(source, "label").layout!["text-font"] = [
        "match",
        ["get", "class"],
        "lake_elevation",
        ["literal", ["Frutiger Neue Italic"]],
        ["literal", [FRUTIGER_BOLD]],
      ];

      expect(layer(run({}, source), "label").layout?.["text-font"]).toEqual([
        "match",
        ["get", "class"],
        "lake_elevation",
        ["literal", ["B612 Italic"]],
        ["literal", ["B612 Bold"]],
      ]);
    });

    it("uses the font of a layer where the table does not fit", () => {
      const result = run({
        fonts: { map: { [FRUTIGER_BOLD]: "B612 Bold" }, layers: { label: "B612 Italic" } },
      });

      expect(layer(result, "label").layout?.["text-font"]).toEqual(["B612 Italic"]);
    });

    it("leaves a font of ours as it is", () => {
      const source = upstream();
      layer(source, "label").layout!["text-font"] = ["B612 Regular"];

      expect(layer(run({}, source), "label").layout?.["text-font"]).toEqual(["B612 Regular"]);
    });

    it("fails for a font that has no counterpart, naming the layer and the font", () => {
      const source = upstream();
      layer(source, "label").layout!["text-font"] = ["Frutiger Neue Black"];

      expect(() => run({}, source)).toThrow(/layer label: no B612 font for "Frutiger Neue Black"/);
    });

    it("fails when a layer of the table is not in the style", () => {
      expect(() => run({ fonts: { map: {}, layers: { nothing: "B612 Bold" } } })).toThrow(
        /layer nothing is not in the upstream style/,
      );
    });

    it("fails when a font that is none of ours is the result", () => {
      expect(() => run({ fonts: { map: { [FRUTIGER_BOLD]: "Arial" } } })).toThrow(
        /font "Arial" is not one of ours/,
      );
    });
  });

  describe("removing layers", () => {
    it("removes them", () => {
      expect(run({ removeLayers: ["poi_rank2"] }).layers.map((l) => l.id)).not.toContain(
        "poi_rank2",
      );
    });

    it("only warns about one that is not there: it is gone, as wanted", () => {
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});

      expect(() => run({ removeLayers: ["gone"] })).not.toThrow();
      expect(warn).toHaveBeenCalledWith(
        expect.stringContaining("layer gone is not in the upstream style"),
      );
      warn.mockRestore();
    });
  });

  describe("changing layers", () => {
    it("sets a property of paint, layout and the layer itself", () => {
      const result = run({
        layers: {
          road: { set: { "paint.line-color": "grey", "layout.line-cap": "round", minzoom: 9 } },
        },
      });

      expect(layer(result, "road")).toMatchObject({
        paint: { "line-color": "grey" },
        layout: { "line-cap": "round" },
        minzoom: 9,
      });
    });

    it("removes a property that is set to null, and a group that stays empty", () => {
      const result = run({ layers: { road: { set: { "paint.line-color": null } } } });

      expect(layer(result, "road").paint).toBeUndefined();
    });

    it("replaces a value wherever it is in an expression", () => {
      const result = run({
        layers: {
          road: {
            replace: {
              "paint.line-color": [
                ["red", "grey"],
                ["darkred", "dimgrey"],
              ],
            },
          },
        },
      });

      expect(layer(result, "road").paint?.["line-color"]).toEqual([
        "interpolate",
        ["linear"],
        ["zoom"],
        7,
        "grey",
        15,
        "dimgrey",
      ]);
    });

    it("replaces a whole list, as in a match", () => {
      const result = run({
        layers: { label: { replace: { "paint.text-color": [[["rail", "cable_car"], ["rail"]]] } } },
      });

      expect(layer(result, "label").paint?.["text-color"]).toEqual([
        "match",
        ["get", "class"],
        ["rail"],
        "red",
        "black",
      ]);
    });

    it("fails when what is to be replaced is not there any more", () => {
      expect(() =>
        run({ layers: { road: { replace: { "paint.line-color": [["blue", "grey"]] } } } }),
      ).toThrow(/layer road paint.line-color: "blue" is not in there any more/);
    });

    it("fails when the property to replace in is not there", () => {
      expect(() =>
        run({ layers: { road: { replace: { "paint.line-width": [[1, 2]] } } } }),
      ).toThrow(/layer road paint.line-width/);
    });

    it("fails for a layer that is not in the style, which is what a rename looks like", () => {
      expect(() => run({ layers: { bridge: { set: { minzoom: 1 } } } })).toThrow(
        /layer bridge is not in the upstream style: renamed or dropped/,
      );
    });

    it("reports every problem at once", () => {
      expect(() =>
        run({ layers: { a: { set: { minzoom: 1 } }, b: { set: { minzoom: 1 } } } }),
      ).toThrow(/layer a[\s\S]*layer b/);
    });
  });

  describe("adding layers", () => {
    const ours: Layer = {
      id: "housenumber",
      type: "symbol",
      layout: { "text-font": ["B612 Regular"] },
    };

    it("puts a layer after another", () => {
      const ids = run({ addLayers: [{ after: "road", layer: ours }] }).layers.map((l) => l.id);

      expect(ids.indexOf("housenumber")).toBe(ids.indexOf("road") + 1);
    });

    it("puts a layer before another", () => {
      const ids = run({ addLayers: [{ before: "road", layer: ours }] }).layers.map((l) => l.id);

      expect(ids.indexOf("housenumber")).toBe(ids.indexOf("road") - 1);
    });

    it("fails when the layer it goes next to is not in the style", () => {
      expect(() => run({ addLayers: [{ after: "gone", layer: ours }] })).toThrow(
        /layer housenumber goes after gone, which is not in the style/,
      );
    });

    it("fails when upstream has a layer of that id now: ours may not be needed", () => {
      expect(() =>
        run({ addLayers: [{ after: "road", layer: { ...ours, id: "label" } }] }),
      ).toThrow(/layer label is in the upstream style now/);
    });

    it("does not change the layer in the configuration", () => {
      const before = JSON.stringify(ours);

      run({ addLayers: [{ after: "road", layer: ours }] });

      expect(JSON.stringify(ours)).toBe(before);
    });
  });
});

describe("replaceIn", () => {
  it("counts what it replaced, and leaves the rest", () => {
    expect(replaceIn(["a", ["b", "a"], { k: "a" }], "a", "z")).toEqual({
      value: ["z", ["b", "z"], { k: "z" }],
      count: 3,
    });
  });

  it("compares lists and objects by what is in them", () => {
    expect(replaceIn([["x", "y"], ["x"]], ["x", "y"], ["z"])).toEqual({
      value: [["z"], ["x"]],
      count: 1,
    });
  });

  it("does not look into what it replaced", () => {
    expect(replaceIn(["a"], "a", ["a", "a"])).toEqual({ value: [["a", "a"]], count: 1 });
  });
});

describe("fontNames", () => {
  it("is the names of a plain list", () => {
    expect(fontNames(["B612 Bold", "B612 Regular"])).toEqual(["B612 Bold", "B612 Regular"]);
  });

  it("is the lists of literals in an expression, and not what it looks at", () => {
    expect(
      fontNames([
        "match",
        ["get", "class"],
        "lake_elevation",
        ["literal", ["B612 Italic"]],
        ["literal", ["B612 Bold"]],
      ]),
    ).toEqual(["B612 Italic", "B612 Bold"]);
  });

  it("is nothing for no font", () => {
    expect(fontNames(undefined)).toEqual([]);
  });
});

describe("strings", () => {
  it("finds every string, however deep", () => {
    expect(strings(["a", ["b", { k: "c" }], 1, null])).toEqual(["a", "b", "c"]);
  });
});

describe("outputs", () => {
  const names = (value: Json) => [...outputs(value).names].sort();

  it("is the string of a literal", () => {
    expect(names("dot_green")).toEqual(["dot_green"]);
    expect(names(["literal", "dot_green"])).toEqual(["dot_green"]);
  });

  it("is the branches of a match, and not what it looks at or compares with", () => {
    expect(
      names([
        "match",
        ["get", "class"],
        "orchard",
        "icon_orchard",
        ["swamp", "marsh"],
        "icon_swamp",
        "icon_none",
      ]),
    ).toEqual(["icon_none", "icon_orchard", "icon_swamp"]);
  });

  it("is the branches of a case, and not its conditions", () => {
    expect(names(["case", ["==", ["get", "class"], "rail"], "icon_rail", "icon_other"])).toEqual([
      "icon_other",
      "icon_rail",
    ]);
  });

  it("is the branches of a step", () => {
    expect(names(["step", ["zoom"], "small", 12, "medium", 15, "large"])).toEqual([
      "large",
      "medium",
      "small",
    ]);
  });

  it("is every member of a coalesce", () => {
    expect(names(["coalesce", ["match", ["get", "a"], "x", "one", "two"], "three"])).toEqual([
      "one",
      "three",
      "two",
    ]);
  });

  it("tells what is made of data, which cannot be checked", () => {
    expect(outputs(["concat", "box_", ["get", "length"]]).dynamic).toEqual([
      JSON.stringify(["concat", "box_", ["get", "length"]]),
    ]);
  });
});

describe("imagesOf", () => {
  it("finds the images of icons and patterns", () => {
    const layers = [
      { id: "a", layout: { "icon-image": "dot_green" } },
      { id: "b", paint: { "fill-pattern": ["match", ["get", "class"], "x", "p1", "p2"] } },
      { id: "c", layout: { "icon-image": "{class}_icon" } },
      { id: "d", paint: { "line-color": "red" } },
    ] as Layer[];

    expect(imagesOf(layers)).toEqual([
      { layer: "a", names: ["dot_green"], dynamic: [] },
      { layer: "b", names: ["p1", "p2"], dynamic: [] },
      { layer: "c", names: [], dynamic: ["{class}_icon"] },
    ]);
  });
});
