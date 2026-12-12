// Builds out/skein-roku.zip: compile, add artwork from the shared icon, zip.
import { Resvg } from "@resvg/resvg-js";
import { ProgramBuilder } from "brighterscript";
import JSZip from "jszip";
import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { brandMark, focusRing, listRing, playerIcons } from "./icons.mjs";
import { setting } from "./env.mjs";

const root = fileURLToPath(new URL("..", import.meta.url));
const staging = join(root, "out/staging");
rmSync(staging, { recursive: true, force: true });

const builder = new ProgramBuilder();
await builder.run({ cwd: root, createPackage: false });
if (builder.getDiagnostics().some((d) => d.severity === 1)) process.exit(1);

const icon = readFileSync(join(root, "../design/skein-icon.svg"), "utf8").replace(/^<svg[^>]*>/, "").replace(/<\/svg>\s*$/, "");
function artwork(name, width, height) {
  const size = Math.round(Math.min(width, height) * 0.8);
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}">
    <rect width="${width}" height="${height}" fill="#101114"/>
    <svg x="${(width - size) / 2}" y="${(height - size) / 2}" width="${size}" height="${size}" viewBox="0 0 200 200">${icon}</svg></svg>`;
  writeFileSync(join(staging, "images", name), new Resvg(svg).render().asPng());
}
mkdirSync(join(staging, "images"), { recursive: true });
artwork("icon_fhd.png", 540, 405);
artwork("icon_hd.png", 290, 218);
artwork("splash_fhd.png", 1920, 1080);
artwork("splash_hd.png", 1280, 720);
playerIcons(join(root, "../design"), staging);
brandMark(join(root, "../design"), staging);
focusRing(staging, "#6AA8FF");
listRing(staging, "#6AA8FF");

// Saves typing the address on a remote; empty unless you set it.
// A --release build leaves it empty, so a package you share holds no address of yours.
const defaultServer = process.argv.includes("--release") ? "" : setting("ROKU_SKEIN_URL");
const manifest = join(staging, "manifest");
writeFileSync(manifest, readFileSync(manifest, "utf8").replace(/^skein_default_server=.*$/m, `skein_default_server=${defaultServer}`));

// ADR 0062: a roku/vX.Y.Z tag sets the version. With no tag the manifest's own numbers stay.
try {
  const tag = execFileSync("git", ["describe", "--tags", "--match", "roku/v*", "--abbrev=0"], { encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] }).trim();
  const [major, minor, build] = tag.replace("roku/v", "").split(".");
  const text = readFileSync(manifest, "utf8");
  writeFileSync(manifest, text.replace(/^major_version=.*$/m, `major_version=${major}`).replace(/^minor_version=.*$/m, `minor_version=${minor}`).replace(/^build_version=.*$/m, `build_version=${build}`));
} catch {
  // No tag yet.
}

const zip = new JSZip();
for (const entry of readdirSync(staging, { recursive: true, withFileTypes: true })) {
  if (!entry.isFile()) continue;
  const path = join(entry.parentPath ?? dirname(entry.name), entry.name);
  zip.file(relative(staging, path), readFileSync(path));
}
writeFileSync(join(root, "out/skein-roku.zip"), await zip.generateAsync({ type: "nodebuffer", compression: "DEFLATE" }));
console.log("Built out/skein-roku.zip");
