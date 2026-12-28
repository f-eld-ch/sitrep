# update-map-styles

Makes the swisstopo map styles in `src/assets/map/styles/` (and their sprites in
`public/map/sprites/`) from the upstream styles, with our changes from `overrides.json`.

```bash
yarn update-map-styles                      # the version in overrides.json
yarn update-map-styles --version v1.27.0    # another version, to see what it brings
yarn update-map-styles --from <directory>   # files from a directory instead of the web
```

How it works, what `overrides.json` holds, what to check afterwards and what its error messages
mean: [docs/development/Map Styles.md](../../../docs/development/Map%20Styles.md).
