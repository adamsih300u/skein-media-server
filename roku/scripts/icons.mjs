// Renders the player's control icons from design/player-icons into the package.
import { Resvg } from "@resvg/resvg-js";
import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

export function playerIcons(designDir, staging) {
  const out = join(staging, "images/player");
  mkdirSync(out, { recursive: true });
  for (const file of readdirSync(join(designDir, "player-icons")).filter((name) => name.endsWith(".svg"))) {
    const svg = readFileSync(join(designDir, "player-icons", file), "utf8");
    const png = new Resvg(svg, { fitTo: { mode: "width", value: 96 } }).render().asPng();
    writeFileSync(join(out, file.replace(".svg", ".png")), png);
  }
}

// The ring and geese without lettering, for the Home screen header.
export function brandMark(designDir, staging) {
  const svg = readFileSync(join(designDir, "skein-mark.svg"), "utf8");
  const png = new Resvg(svg, { fitTo: { mode: "width", value: 128 } }).render().asPng();
  writeFileSync(join(staging, "images/player/skein-mark.png"), png);
}

// The Home rows' sliding focus ring, as a nine-patch: 4 px lines, 46 px clear above the top line for the row label.
// The black marks on the outer edge show the part that stretches.
export function focusRing(staging, color) {
  const rect = (x, y, w, h, fill) => `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}"/>`;
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="60" shape-rendering="crispEdges">
    ${rect(1, 47, 12, 4, color)}${rect(1, 55, 12, 4, color)}${rect(1, 47, 4, 12, color)}${rect(9, 47, 4, 12, color)}
    ${rect(5, 0, 4, 1, "#000")}${rect(0, 51, 1, 4, "#000")}</svg>`;
  writeFileSync(join(staging, "images/player/focus.9.png"), new Resvg(svg).render().asPng());
}

// The same sliding ring for list rows (side menu, guide, music, accounts): 4 px lines, no clear band.
export function listRing(staging, color) {
  const rect = (x, y, w, h, fill) => `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}"/>`;
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" shape-rendering="crispEdges">
    ${rect(1, 1, 12, 4, color)}${rect(1, 9, 12, 4, color)}${rect(1, 1, 4, 12, color)}${rect(9, 1, 4, 12, color)}
    ${rect(5, 0, 4, 1, "#000")}${rect(0, 5, 1, 4, "#000")}</svg>`;
  writeFileSync(join(staging, "images/player/list-focus.9.png"), new Resvg(svg).render().asPng());
}
