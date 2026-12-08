// Writes source/lib/theme.gen.bs from the web client's color tokens, so both
// look like the same app.
import { readFileSync, writeFileSync } from "node:fs";

const css = readFileSync(new URL("../../web/src/app.css", import.meta.url), "utf8");
const root = css.match(/:root\s*\{([^}]*)\}/)?.[1] ?? "";
const colors = [...root.matchAll(/--([\w-]+):\s*#([0-9a-fA-F]{6})\b/g)].map(([, name, hex]) => [
  name.replace(/-(\w)/g, (_, c) => c.toUpperCase()),
  `0x${hex.toUpperCase()}FF`,
]);
if (colors.length === 0) throw new Error("no color tokens found in web/src/app.css");

const out = [
  "' Generated from web/src/app.css by scripts/gen-theme.mjs. Do not edit.",
  "namespace Theme",
  "    function colors() as object",
  "        return {",
  ...colors.map(([n, v]) => `            ${n}: "${v}"`),
  "        }",
  "    end function",
  "end namespace",
  "",
];
writeFileSync(new URL("../source/lib/theme.gen.bs", import.meta.url), out.join("\n"));
