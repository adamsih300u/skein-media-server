// Settings for the build and install scripts: the environment first, then
// the repository's gitignored .env.
import { existsSync, readFileSync } from "node:fs";

const file = new URL("../../.env", import.meta.url);
const fromFile = Object.fromEntries(
  (existsSync(file) ? readFileSync(file, "utf8") : "")
    .split("\n")
    .map((line) => line.match(/^([A-Z0-9_]+)=(.*)$/))
    .filter(Boolean)
    .map(([, key, value]) => [key, value.trim().replace(/^(["'])(.*)\1$/, "$2")]),
);

export const setting = (name) => process.env[name] || fromFile[name] || "";

export function required(name) {
  const value = setting(name);
  if (!value) {
    console.error(`${name} is not set. Add it to .env and run this again.`);
    process.exit(1);
  }
  return value;
}
