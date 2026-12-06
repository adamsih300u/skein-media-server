import { mount } from "svelte";
import App from "./App.svelte";
import { appearance } from "./lib/appearance.svelte";
import { browserCapabilities } from "./lib/playback/capabilities";
import "./app.css";

const target = document.getElementById("app");
if (!target) throw new Error("#app element missing from index.html");

void appearance.init();
// Worked out now, so the first track doesn't wait on codec checks.
void browserCapabilities();

export default mount(App, { target });
