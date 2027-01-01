import "@kenn-io/kit-ui/theme.css";
import "./app.css";
import { initTheme, setHighContrast, setThemeMode } from "@kenn-io/kit-ui";
import { mount } from "svelte";
import App from "./App.svelte";
import { DEMO } from "./lib/demo";
import { load } from "./lib/storage";

// Kitchen screens start light and high contrast. A device can change both
// in Setup; the theme store remembers the choice.
const firstRun = load("kit-ui-theme") === null;
initTheme();
if (firstRun) {
  setThemeMode("light");
  setHighContrast(true);
}

const target = document.getElementById("app");
if (!target) throw new Error("missing #app");

async function open(root: HTMLElement) {
  // Written out so the normal build drops the demo's code altogether.
  if (import.meta.env.MODE === "demo") {
    const { startDemo } = await import("./demo/start");
    await startDemo(root);
  }
  mount(App, { target: root });
}
void open(target);

// Keep the app's own files on the device, so the screens open and a check
// can be kept when the Kishtin computer cannot be reached. Needs a secure
// connection, which paired tablets and the Kishtin computer itself have.
if (!DEMO && "serviceWorker" in navigator && window.isSecureContext && !import.meta.env.DEV) {
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch(() => {
      // The app works without it; it only cannot open while offline.
    });
  });
}
