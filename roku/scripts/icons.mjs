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
