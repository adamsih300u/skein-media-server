// Prints the Roku's debug console. Usage: npm run logs -- [seconds]
import { connect } from "node:net";
import { required } from "./env.mjs";

const host = required("ROKU_HOST");
const seconds = Number(process.argv[2] ?? 20);
const socket = connect(8085, host);
socket.pipe(process.stdout);
socket.on("error", (err) => {
  console.error(`Can't open the debug console on ${host}: ${err.message}`);
  process.exit(1);
});
setTimeout(() => process.exit(0), seconds * 1000);
