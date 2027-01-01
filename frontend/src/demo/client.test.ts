import { expect, test } from "bun:test";
import { connectWorker, type FromWorker, type ToWorker } from "./client";

// A worker that records what it is sent and says what the test tells it to.
function fake() {
  const sent: ToWorker[] = [];
  const worker = {
    onmessage: null as ((e: { data: FromWorker }) => void) | null,
    onerror: null as ((e: unknown) => void) | null,
    postMessage: (m: ToWorker) => void sent.push(m),
  };
  const say = (data: FromWorker) => worker.onmessage?.({ data });
  return { worker, sent, say };
}

const login = { device_key: "kishtin_key_x", login: {} as never };
const bytes = (s: string) => new TextEncoder().encode(s).buffer as ArrayBuffer;
const tick = () => new Promise((r) => setTimeout(r, 0));

async function ready() {
  const f = fake();
  const failures: string[] = [];
  const connected = connectWorker(f.worker, () => {}, (m) => failures.push(m));
  f.say({ type: "ready", login });
  return { ...f, failures, ...(await connected) };
}

test("progress is passed on and ready gives the login", async () => {
  const f = fake();
  const seen: number[][] = [];
  const connected = connectWorker(f.worker, (loaded, total) => seen.push([loaded, total]));
  f.say({ type: "progress", loaded: 1, total: 2 });
  f.say({ type: "ready", login });
  expect((await connected).login).toEqual(login);
  expect(seen).toEqual([[1, 2]]);
});

test("a request goes to the worker and its reply comes back", async () => {
  const { transport, sent, say } = await ready();
  const reply = transport("/api/orders?open=true", { method: "POST", headers: { "X-Kishtin-Session": "s" }, body: "hi" });
  await tick();
  const m = sent[0] as Extract<ToWorker, { type: "request" }>;
  expect([m.type, m.method, m.path, m.headers["x-kishtin-session"]]).toEqual(["request", "POST", "/api/orders?open=true", "s"]);
  expect(new TextDecoder().decode(m.body!)).toBe("hi");
  say({ type: "head", id: m.id, status: 201, headers: { "Content-Type": "text/plain" } });
  const res = await reply;
  say({ type: "chunk", id: m.id, data: bytes("o") });
  say({ type: "chunk", id: m.id, data: bytes("k") });
  say({ type: "end", id: m.id });
  expect([res.status, res.headers.get("content-type"), await res.text()]).toEqual([201, "text/plain", "ok"]);
});

test("a 204 has no body", async () => {
  const { transport, sent, say } = await ready();
  const reply = transport("/api/auth/logout", { method: "POST" });
  await tick();
  const { id } = sent[0] as { id: number };
  say({ type: "head", id, status: 204, headers: {} });
  say({ type: "end", id });
  expect((await reply).body).toBeNull();
});

test("aborting cancels the request, before the reply and during it", async () => {
  const { transport, sent, say } = await ready();
  const before = new AbortController();
  const first = transport("/api/events", { signal: before.signal });
  await tick();
  before.abort();
  await expect(first).rejects.toMatchObject({ name: "AbortError" });

  const during = new AbortController();
  const second = transport("/api/events", { signal: during.signal });
  await tick();
  const { id } = sent.at(-1) as { id: number };
  say({ type: "head", id, status: 200, headers: {} });
  const reader = (await second).body!.getReader();
  during.abort();
  await expect(reader.read()).rejects.toMatchObject({ name: "AbortError" });
  expect(sent.filter((m) => m.type === "cancel").length).toBe(2);
});

test("a failure to start is reported", async () => {
  const f = fake();
  const failures: string[] = [];
  const connected = connectWorker(f.worker, () => {}, (m) => failures.push(m));
  f.say({ type: "failed", message: "no" });
  await expect(connected).rejects.toThrow("no");
  expect(failures).toEqual(["no"]);
});

test("a failure after starting is reported and ends what is waiting", async () => {
  const { transport, worker, failures } = await ready();
  const reply = transport("/api/kitchen", {});
  await tick();
  worker.onerror?.(new Event("error"));
  await expect(reply).rejects.toThrow();
  expect(failures.length).toBe(1);
});
