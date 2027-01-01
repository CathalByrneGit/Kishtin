// Runs Kishtin, compiled to WebAssembly, and relays messages between it and
// the page. A classic worker, because Go's wasm_exec.js is loaded with
// importScripts.

// The build version, so an update never mixes old and new files.
const version = self.location.search;

importScripts("wasm_exec.js" + version);

self.kishtinPost = (message) => self.postMessage(message, message.data ? [message.data] : []);

self.onmessage = ({ data }) => {
  if (data.type === "request") {
    self.kishtinRequest(data.id, data.method, data.path, JSON.stringify(data.headers), data.body);
  } else if (data.type === "cancel") {
    self.kishtinCancel(data.id);
  }
};

async function download() {
  const response = await fetch("kishtin.wasm.bin" + version);
  if (!response.ok) throw new Error(`downloading the demo: ${response.status}`);
  // With a Content-Encoding the length is of the packed bytes, not of what
  // is read here, so no total is given.
  const total = response.headers.has("Content-Encoding") ? 0 : Number(response.headers.get("Content-Length")) || 0;
  const reader = response.body.getReader();
  const parts = [];
  let loaded = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    parts.push(value);
    loaded += value.length;
    self.postMessage({ type: "progress", loaded, total });
  }
  return new Blob(parts);
}

async function load() {
  let program = await download();
  // The file is gzip. A server may already have unpacked it.
  const start = new Uint8Array(await program.slice(0, 2).arrayBuffer());
  if (start[0] === 0x1f && start[1] === 0x8b) {
    program = await new Response(program.stream().pipeThrough(new DecompressionStream("gzip"))).blob();
  }
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(await program.arrayBuffer(), go.importObject);
  await go.run(instance);
  throw new Error("the demo stopped");
}

load().catch((error) => self.postMessage({ type: "failed", message: String(error?.message ?? error) }));
