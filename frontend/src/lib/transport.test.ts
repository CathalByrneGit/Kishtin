import { expect, test } from "bun:test";
import { request, setTransport } from "./transport";

test("requests go to fetch until another transport is set", async () => {
  const seen: string[] = [];
  const real = globalThis.fetch;
  globalThis.fetch = (async (path: string) => (seen.push(`fetch ${path}`), new Response("a"))) as typeof fetch;
  try {
    await request("/api/kitchen", {});
    setTransport(async (path) => (seen.push(`worker ${path}`), new Response("b")));
    expect(await (await request("/api/menu", {})).text()).toBe("b");
  } finally {
    globalThis.fetch = real;
  }
  expect(seen).toEqual(["fetch /api/kitchen", "worker /api/menu"]);
});
