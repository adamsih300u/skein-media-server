// Sideloads out/skein-roku.zip onto a Roku in developer mode.
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { required } from "./env.mjs";

const host = required("ROKU_HOST");
const password = required("ROKU_DEV_PASSWORD");
const zip = fileURLToPath(new URL("../out/skein-roku.zip", import.meta.url));

// The password goes to curl on stdin, so it never shows in the process list.
const quoted = `rokudev:${password}`.replace(/\\/g, "\\\\").replace(/"/g, '\\"');
const run = spawnSync(
  "curl",
  ["-sS", "-m", "90", "--digest", "-K", "-", "-F", "mysubmit=Install", "-F", `archive=@${zip}`, `http://${host}/plugin_install`],
  { input: `user = "${quoted}"\n`, encoding: "utf8" },
);
if (run.status !== 0) {
  console.error(`Can't reach the installer on ${host}. Check that developer mode is on, then restart the Roku.\n${run.stderr}`);
  process.exit(1);
}
const messages = [...run.stdout.matchAll(/"text":"([^"]*)"|<font color="red">([^<]*)</g)].map((m) => m[1] ?? m[2]).filter(Boolean);
console.log(messages.join("\n") || "No answer from the installer. Check ROKU_DEV_PASSWORD.");
process.exit(/Install Success|Identical to previous/i.test(run.stdout) ? 0 : 1);
