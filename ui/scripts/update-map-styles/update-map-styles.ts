/**
 * Brings the swisstopo map styles in `src/assets/map/styles` up to date with a version of the
 * styles at swisstopo, and puts our changes on them again. See README.md.
 *
 *   yarn update-map-styles [--version v1.26.0] [--from <directory>]
 */
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { migrate, validateStyleMin } from "@maplibre/maplibre-gl-style-spec";
import type { StyleSpecification } from "@maplibre/maplibre-gl-style-spec";
import { type Config, type StyleJson, transformStyle } from "./transform.ts";

const here = import.meta.dirname;
const root = path.resolve(here, "../..");
const stylesDirectory = path.join(root, "src/assets/map/styles");
const spritesDirectory = path.join(root, "public/map/sprites");
const BASE_URL = "https://vectortiles.geo.admin.ch/styles";

function option(name: string): string | undefined {
  const at = process.argv.indexOf(name);

  return at === -1 ? undefined : process.argv[at + 1];
}

/** The style as swisstopo publishes it, from the web or from a directory with `<name>.json`. */
async function fetchStyle(
  name: string,
  version: string,
  from?: string,
): Promise<StyleSpecification> {
  if (from) return JSON.parse(fs.readFileSync(path.join(from, `${name}.json`), "utf8"));

  const url = `${BASE_URL}/${name}/${version}/style.json`;
  const response = await fetch(url);
  if (!response.ok) throw new Error(`${url}: ${response.status}`);

  return (await response.json()) as StyleSpecification;
}

const PNG_SIGNATURE = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);

/** The four files of a sprite: its index and image, for normal and double pixel density. */
const SPRITE_FILES = ["sprite.json", "sprite.png", "sprite@2x.json", "sprite@2x.png"];

/**
 * The sprite that belongs to a style, as swisstopo publishes it, or from `<directory>/<name>/`.
 * The images of the style are drawn from it, so it comes with the style: a new version may redraw
 * icons or bring new ones.
 */
async function fetchSprite(
  name: string,
  version: string,
  from?: string,
): Promise<Map<string, Buffer> | undefined> {
  const files = new Map<string, Buffer>();
  for (const file of SPRITE_FILES) {
    if (from) {
      const local = path.join(from, name, file);
      if (!fs.existsSync(local)) return undefined;
      files.set(file, fs.readFileSync(local));
      continue;
    }

    const url = `${BASE_URL}/${name}/${version}/sprite/${file}`;
    const response = await fetch(url);
    if (!response.ok) throw new Error(`${url}: ${response.status}`);
    files.set(file, Buffer.from(await response.arrayBuffer()));
  }

  return files;
}

const config = JSON.parse(fs.readFileSync(path.join(here, "overrides.json"), "utf8")) as Config;
const version = option("--version") ?? config.upstreamVersion;
const from = option("--from");

const readIcons = (file: string): string[] =>
  fs.existsSync(file) ? Object.keys(JSON.parse(fs.readFileSync(file, "utf8"))) : [];

const written: string[] = [];
for (const style of Object.values(config.styles)) {
  const upstream = migrate(await fetchStyle(style.upstream, version, from));
  const result = transformStyle(
    upstream as unknown as StyleJson,
    style,
    config,
  ) as unknown as StyleSpecification;

  const errors = validateStyleMin(result);
  if (errors.length > 0) {
    throw new Error(
      `${style.output} is not a valid style:\n  ${errors.map((error) => error.message).join("\n  ")}`,
    );
  }

  const file = path.join(stylesDirectory, style.output);
  fs.writeFileSync(file, `${JSON.stringify(result, null, 2)}\n`);
  written.push(file);
  console.log(`${style.output}: ${upstream.name} -> ${result.layers.length} layers`);

  // Its sprite, under the name the style asks for.
  const sprite = await fetchSprite(style.upstream, version, from);
  if (!sprite) {
    console.warn(`  no sprite for ${style.upstream} in ${from}: the sprite is left as it is`);
    continue;
  }
  const name = path.basename(style.sprite);
  const before = readIcons(path.join(spritesDirectory, `${name}.json`));
  for (const [file, content] of sprite) {
    // A sprite image that is not a PNG (saved still compressed, say) makes the map drop every image
    // of every sprite of the style, so it is refused here.
    if (file.endsWith(".png") && !content.subarray(0, 8).equals(PNG_SIGNATURE)) {
      throw new Error(
        `${style.upstream} ${file} is not a PNG file: was it saved still compressed?`,
      );
    }
    const target = path.join(spritesDirectory, file.replace("sprite", name));
    fs.writeFileSync(target, content);
    if (target.endsWith(".json")) written.push(target);
  }
  const after = readIcons(path.join(spritesDirectory, `${name}.json`));
  const gone = before.filter((icon) => !after.includes(icon));
  const added = after.filter((icon) => !before.includes(icon));
  console.log(
    `  sprite ${name}: ${after.length} icons, ${added.length} new${added.length ? ` (${added.join(", ")})` : ""}, ${gone.length} gone${gone.length ? ` (${gone.join(", ")})` : ""}`,
  );
}

// The files are formatted like the rest of the project.
execFileSync(path.join(root, "node_modules/.bin/oxfmt"), written, { stdio: "inherit" });
if (version !== config.upstreamVersion) {
  console.log(`\nUsed ${version}: set "upstreamVersion" in overrides.json to keep it.`);
}
