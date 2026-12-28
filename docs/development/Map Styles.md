# Map styles

The base maps of the application (the light map and the satellite map) are drawn from two
[MapLibre styles](https://maplibre.org/maplibre-style-spec/) that swisstopo publishes. They are not
edited by hand: they are generated from the upstream style plus our changes, so that taking a new
upstream version is a matter of running one command.

## Where things are

| What | Where |
| --- | --- |
| The generated styles | `ui/src/assets/map/styles/ch.swisstopo.leichte-basiskarte.vt.json` (light), `...-imagery.vt.json` (satellite) |
| Our changes to them | `ui/scripts/update-map-styles/overrides.json` |
| The script | `ui/scripts/update-map-styles/` (`yarn update-map-styles` in `ui/`) |
| Sprites (icons of the map) | `ui/public/map/sprites/basemap*` and `imagery*` (`.json` and `.png`, normal and `@2x`) |
| Fonts (glyphs) | `ui/public/map/fonts/<font stack>/<range>.pbf`: B612 Regular, Bold, Italic and Bold Italic |
| Checks of the result | `ui/src/assets/map/styles/mapStyles.test.ts` |
| Checks of the script | `ui/scripts/update-map-styles/transform.test.ts` |

Never edit the generated files or the sprites: the next update overwrites them. Change
`overrides.json` and run the script. They are marked `linguist-generated` in `.gitattributes`, so
GitHub collapses them in pull request diffs: review `overrides.json` and the script output summary
instead.

## Updating to a new upstream version

```bash
cd ui
yarn update-map-styles --version v1.27.0   # try a version; without --version the one in overrides.json
```

1. The script downloads `https://vectortiles.geo.admin.ch/styles/<name>/<version>/style.json` for both
   styles, applies `overrides.json`, validates the result and writes the files, formatted like the
   rest of the project. It also downloads the sprite of each style into `ui/public/map/sprites/` and
   prints which icons are new or gone.
2. When it succeeds, set `upstreamVersion` in `overrides.json` to the version you used.
3. `yarn test --run src/assets/map/styles` checks the result (see [Checks](#checks)).
4. Look at the map (see the list below), then commit the styles and the sprites together.
5. Refresh the screenshots of the user documentation. They live in the website repository (see
   [README](README.md)); the `refresh-docs-screenshots` skill does it.

**The version in the URL is not the version in the style's name.** The URL version `v1.26.0` serves
`lightbasemap_v1.19.0`. Use the URL version for `--version`.

`--from <directory>` reads the style from `<directory>/<style name>.json` and the sprite from
`<directory>/<style name>/sprite{,@2x}.{json,png}` instead of the web, for example to repeat an
update offline. A style name is `ch.swisstopo.lightbasemap.vt` or `ch.swisstopo.imagerybasemap.vt`.

### What to look at on the map

- Zoom levels 8, 12, 15 and 17, over a city and over the mountains.
- German, French and Italian: place names and the icons that depend on the language.
- Light and dark theme, with the light map and with the satellite map.
- Public transport (rail, bridges, cable cars) and railway stations: they are grey on purpose, where
  upstream draws them red.
- House numbers at zoom 17 and above (light map), the white veil over the satellite image.
- Offline, on a server with local map tiles: block `*geo.admin.ch*` in the browser's developer tools.
  The light map must still draw, labels included (the satellite map needs swisstopo online, it has no
  offline tiles).

## `overrides.json`

```jsonc
{
  "upstreamVersion": "v1.26.0",
  "glyphs": "/map/fonts/{fontstack}/{range}.pbf",
  "tiles": { "from": "https://vectortiles.geo.admin.ch/tiles/", "to": "/api/v2/tiles/" },
  "fonts": { "allowed": ["B612 Regular", "B612 Bold", "B612 Italic", "B612 Bold Italic"] },
  "styles": {
    "lightbasemap": {
      "output": "ch.swisstopo.leichte-basiskarte.vt.json",
      "upstream": "ch.swisstopo.lightbasemap.vt",
      "sprite": "/map/sprites/basemap",
      "sourceRenames": { "relief_v1.0.0": "terrain_v1.0.0" },
      "removeLayers": ["poi_rank2"],
      "layers": {
        "public_transport": { "set": { "paint.line-color": ["interpolate", ...] } },
        "poi_rank1": { "replace": { "paint.text-color": [["rgba(255, 50, 50, 1)", "rgba(18, 16, 16, 1)"]] } }
      },
      "addLayers": [{ "after": "building", "layer": { "id": "housenumber", ... } }],
      "fonts": { "map": { "Frutiger Neue Condensed Bold": "B612 Bold", ... }, "layers": { "transportation_label": "B612 Italic" } }
    }
  }
}
```

| Key | Does |
| --- | --- |
| `sourceRenames` | Gives a source another name here (and the layers that use it). |
| `removeLayers` | Drops layers. One that is not in the style any more only gives a warning. |
| `layers.<id>.set` | Sets a property by path: `paint.<name>`, `layout.<name>` or a property of the layer such as `filter`. `null` removes it. |
| `layers.<id>.replace` | Replaces a value inside a property: every part equal to the first value becomes the second, wherever it is in the expression. Prefer it over `set` where upstream may change the rest of the property: red becomes grey, and a new branch that upstream adds stays. |
| `addLayers` | Adds a layer of ours after or before a layer of the style. |
| `fonts.map` | Upstream font stack to ours. Applies to plain lists and to fonts inside expressions (`match`, `case`). |
| `fonts.layers` | Gives all text of one layer a font, where the table does not fit. |

The tiles of the style are always taken from our server (`/api/v2/tiles/...`), and the glyphs and
sprite from `/map/...`, which the application serves itself. Everything must work without access to
swisstopo, except the satellite imagery.

### Our changes

| Change | Why |
| --- | --- |
| Tiles, glyphs and sprite served locally | Offline operation: the browser does not need swisstopo for the light map (see the administrator guide on offline map tiles on <https://sitrep.ch/docs/>). |
| B612 for all text | One font for the whole application, with glyphs we ship. A label in a font we do not ship does not draw offline. |
| Grey rail, transit, cable car and station symbols and labels | Upstream draws them red. |
| No `poi_rank2` and `poi_rank3` | They were never part of our map. Upstream still has `poi_rank2`, so it is removed again. |
| `housenumber` layer (light map) | House numbers at high zoom levels. |
| `satellite-mute-scrim` (satellite map) | A veil over the image so that drawn symbols stand out (#1845). |
| Expressions that cannot take a missing property (light map) | A hamlet has no `population`, a lake name may have no `direction`, and the elevation and depth of a lake are numbers where the text needs a string. Upstream's expressions throw for those features, and MapLibre writes "Expected value to be of type number, but found null" to the console and falls back to the default. `overrides.json` wraps them (`coalesce` with 0, `to-string`). |
| `terrain_v1.0.0` instead of `relief_v1.0.0` | The name our styles have always used for the relief source. |

## Console warnings about expressions

`Expected value to be of type number, but found null instead. Falling back to ...` means that an
expression of the style read a property that some feature of the tile does not have. It is a property
of the data and the style together, and the styles of swisstopo have some of these (the previous
version had them for `place_hamlet_isolated_dwelling` and `lake_elevation`). MapLibre warns once per
expression and uses the default for that feature.

To find them for a new version, evaluate the style's expressions on real tiles: fetch a few dozen tiles
from `https://vectortiles.geo.admin.ch/tiles/ch.swisstopo.base.vt/v1.0.0/<z>/<x>/<y>.pbf` (cities,
lakes, mountains, the four language regions, zoom 7 to 14), and for each layer evaluate every
data-driven property of each feature that passes the layer's filter with `createExpression(...)
.evaluateWithoutErrorHandling(...)` of `@maplibre/maplibre-gl-style-spec` (it throws where the map
warns). Fix what it finds with a `replace` in `overrides.json`, as for the layers above. For the
version of this document, 137 tiles found three errors, which are fixed.

## When the script fails

The script lists every problem at once. The messages mean:

| Message | What happened | What to do |
| --- | --- | --- |
| `layer <id> is not in the upstream style: renamed or dropped?` | An override refers to a layer that upstream renamed or removed. | Find the new id in the upstream style (a renamed layer is often a merged one), and move the override. If the layer is gone, delete the override. |
| `layer <id> <path>: <value> is not in there any more` | A `replace` does not find its value: upstream changed that property. | Look at the property upstream. The replace may be unnecessary now, or need a new value. |
| `layer <id> is in the upstream style now: is ours still needed?` | A layer of ours (`addLayers`) now exists upstream with the same id. | Use upstream's layer and drop ours, or rename ours. |
| `layer <id> goes after <id>, which is not in the style` | The layer it is placed next to was renamed. | Pick another anchor. |
| `layer <id>: no B612 font for "<font>"` | Upstream uses a font that is not in `fonts.map`. | Add it, or set the font of that layer in `fonts.layers`. Frutiger Neue Condensed Bold, Medium, Regular and Italic map to B612 Bold, Regular (Bold in the satellite style for Medium), Regular and Italic. |

## Sprites

There are two sprites, one for each style, and they are not merged. The light style draws dark icons
and the satellite style white ones, and 16 names (`box_white_grey_casing_*`, `dot_red`, `dot_blue`,
`square_red`, `waterfall_blue`) are in both with different pixels. The BABS symbols that users draw
are another sprite, added at runtime (`withBabsSprite`), and are not touched here.

The sprite of a version belongs to the style of that version: upstream redraws icons and adds new
ones, and the style's colours follow. The script therefore takes both from the same version.

## Checks

`mapStyles.test.ts` fails when the generated styles break what the application relies on:

- no font of swisstopo is left (`Frutiger`), and every text uses one of our four stacks, whose glyphs
  exist in `ui/public/map/fonts`;
- the sources are `base` and `terrain`/`swissimage_wmts`, the vector tiles come from `/api/v2/tiles/`,
  and only the `base` and `relief` tilesets (version 1.0.0) are used, the ones the backend can serve
  offline;
- every layer draws from a source that exists, and the layer ids are unique;
- our layers are there, and `poi_rank2` and `poi_rank3` are not;
- every image the layers draw is in the sprite. A road number's image is built from its length
  (`box_white_grey_casing_<n>`); the sprite has one for each length from 1 to 12.

If an image is missing after an update, a new upstream sprite did not come with it: run the script
again with the sprite, or change the layer's image in `overrides.json`.

## Notes on the script

- It is TypeScript that Node runs directly (type stripping), so there is no build step. It has its own
  `tsconfig.json` in `ui/scripts`; `yarn typecheck` checks both.
- The upstream style goes through the `migrate` function of the style specification first, so older
  styles with legacy filters and functions come out as expressions.
- `transform.ts` has the logic and no side effects, which is what `transform.test.ts` tests; the
  command line, the download and the file writing are in `update-map-styles.ts`.
