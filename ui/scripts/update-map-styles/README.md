# Updating the swisstopo map styles

The two map styles in `src/assets/map/styles/` are not edited by hand. They are made from the
styles that swisstopo publishes, with our changes put on them again:

```bash
yarn update-map-styles                      # the version in overrides.json
yarn update-map-styles --version v1.27.0    # another version, to see what it brings
yarn update-map-styles --from <directory>   # files <style name>.json, e.g. from an earlier download
```

It downloads `https://vectortiles.geo.admin.ch/styles/<name>/<version>/style.json`, changes it as
`overrides.json` says, checks the result and writes it, formatted like the rest of the project. It
also downloads the sprite of the style (`.../<version>/sprite/sprite{,@2x}.{json,png}`) into
`public/map/sprites/`, unchanged: a new version redraws icons and brings new ones, and the style is
made for its own sprite. With `--from <directory>` the sprite files are read from
`<directory>/<style name>/sprite{,@2x}.{json,png}`, and left as they are when they are not there.

There are two sprites and they are not merged: the light style draws dark icons and the satellite
style white ones, and 16 names (`box_white_grey_casing_*`, `dot_red`, `dot_blue`, `square_red`,
`waterfall_blue`) are in both with different pixels.

The version is the one in the URL. It is not the version in the name of the style: the URL version
`v1.26.0` gives `lightbasemap_v1.19.0`.

## What is changed

|                       |                                                                                                                                                                                                                      |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tiles, glyphs, sprite | The vector tiles come from our server (`/api/v2/tiles/...`, so they work offline), the glyphs from `/map/fonts` and the sprite from `/map/sprites`. The relief source is called `terrain_v1.0.0` in the light style. |
| Fonts                 | Every font is one of our four B612 stacks (`fonts` in `overrides.json`). This includes the fonts inside expressions. Where the table does not fit a layer, `fonts.layers` names its font.                            |
| Layers                | `layers` changes single layers: `set` a property, or `replace` a value inside one. `removeLayers` drops layers. `addLayers` adds ours, after or before a layer of the style.                                         |

Red is for what the users draw, so the lines and labels of public transport are grey. The
overrides are written as what they mean (red becomes grey) and not as a copy of a layer, so that
upstream changes to the rest of a layer come through.

## When upstream changes something that we changed

The script fails, and says where, when

- a layer in `layers`, `fonts.layers` or `addLayers` is not in the upstream style any more
  (renamed or dropped),
- a value in a `replace` is not in the property any more (upstream changed it, so our change may
  no longer be needed or no longer fits),
- a layer that we add is in the upstream style now,
- a font has no counterpart in the table.

Fix `overrides.json`, and run it again. Look at the new upstream style to see what the layer is
called now (a layer that was renamed is often the one that was merged with another).

## After an update

1. `yarn test --run src/assets/map/styles` checks the result: no font of swisstopo, only our font
   stacks (whose glyphs exist), only the `base` and `relief` tilesets, every image is in our sprite.
   If an image is missing, the sprite in `public/map/sprites` has to get it.
2. Look at the map in the key zoom levels, in German, French and Italian, in the light and the dark
   theme, with the basemap and the satellite map.
3. Refresh the screenshots of the user documentation.
