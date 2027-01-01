// Starts the browser demo: shows progress while Kishtin downloads and makes
// its invented kitchen, then points the screens at it, logged in.

import { pairDevice, startSession } from "../lib/session.svelte";
import { setTransport } from "../lib/transport";
import { connectWorker, type WorkerLike } from "./client";
import "./start.css";

const FAILED = "The demo could not start. It needs an up-to-date browser and a working connection.";

function element<K extends keyof HTMLElementTagNameMap>(tag: K, text = "", className = ""): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  e.textContent = text;
  e.className = className;
  return e;
}

/** showFailure replaces the page, also after the app has opened: nothing on
 *  it can work any more. */
function showFailure(): void {
  if (document.querySelector(".demo-failed")) return;
  const box = element("div", "", "demo-loading demo-failed");
  box.setAttribute("role", "alert");
  const again = element("button", "Try again");
  again.type = "button";
  again.onclick = () => location.reload();
  box.append(element("p", FAILED), again);
  document.body.replaceChildren(box);
}

const megabytes = (n: number) => (n / 1_000_000).toFixed(1);

/** startDemo resolves when the app can mount. */
export async function startDemo(target: HTMLElement): Promise<void> {
  const loading = element("div", "", "demo-loading");
  loading.setAttribute("role", "status");
  const progress = element("p", "", "num");
  loading.append(element("p", "Starting the demo kitchen…"), progress);
  target.append(loading);

  try {
    const worker = new Worker(new URL(`worker.js?v=${__DEMO_VERSION__}`, document.baseURI));
    const { transport, login } = await connectWorker(
      worker as unknown as WorkerLike,
      (loaded, total) => {
        progress.textContent = total > 0 ? `${megabytes(Math.min(loaded, total))} of ${megabytes(total)} MB` : `${megabytes(loaded)} MB`;
      },
      showFailure,
    );
    setTransport(transport);
    pairDevice(login.device_key);
    startSession(login.login);
    loading.remove();
  } catch (err) {
    loading.remove();
    showFailure();
    throw err;
  }
}
