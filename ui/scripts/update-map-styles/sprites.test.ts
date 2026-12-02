import fs from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";

/**
 * The sprites of the map styles are files that are downloaded and copied, so they can be wrong in
 * ways that no style test sees. The map loads all sprites of a style together: one image file that
 * cannot be decoded (for a screen with double pixel density, the @2x one) and none of the images of
 * any sprite are there, the symbols that users drew included.
 */

const directory = path.resolve(import.meta.dirname, "../../public/map/sprites");
const PNG_SIGNATURE = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);

interface Icon {
  x: number;
  y: number;
  width: number;
  height: number;
  pixelRatio: number;
}

const size = (file: string) => {
  const png = fs.readFileSync(path.join(directory, file));
  // IHDR comes right after the signature: length, "IHDR", then width and height.
  return {
    signature: png.subarray(0, 8),
    width: png.readUInt32BE(16),
    height: png.readUInt32BE(20),
  };
};
const index = (file: string) =>
  JSON.parse(fs.readFileSync(path.join(directory, file), "utf8")) as Record<string, Icon>;

describe.each(["basemap", "imagery"])("the %s sprite", (name) => {
  it.each(["", "@2x"])("has an image%s that is a PNG file", (density) => {
    expect(size(`${name}${density}.png`).signature).toEqual(PNG_SIGNATURE);
  });

  it("has an image twice as large for the double pixel density", () => {
    const normal = size(`${name}.png`);
    const double = size(`${name}@2x.png`);

    expect(double.width).toBe(normal.width * 2);
    expect(double.height).toBe(normal.height * 2);
  });

  it.each([
    ["", 1],
    ["@2x", 2],
  ])("has icons%s with the pixel ratio %i, inside the image", (density, ratio) => {
    const { width, height } = size(`${name}${density}.png`);
    const outside = Object.entries(index(`${name}${density}.json`)).filter(
      ([, icon]) =>
        icon.pixelRatio !== ratio ||
        icon.x < 0 ||
        icon.y < 0 ||
        icon.x + icon.width > width ||
        icon.y + icon.height > height,
    );

    expect(outside.map(([icon]) => icon)).toEqual([]);
  });

  it("has the same icons for both pixel densities, each twice as large", () => {
    const normal = index(`${name}.json`);
    const double = index(`${name}@2x.json`);

    expect(Object.keys(double).sort()).toEqual(Object.keys(normal).sort());
    for (const [icon, rect] of Object.entries(normal)) {
      expect({ icon, width: double[icon].width, height: double[icon].height }).toEqual({
        icon,
        width: rect.width * 2,
        height: rect.height * 2,
      });
    }
  });
});
