// The page's end of the demo worker: it turns the screens' requests into
// messages and the worker's replies back into Responses.

import type { Schemas } from "../lib/api";
import type { Transport } from "../lib/transport";

export type ToWorker =
  | { type: "request"; id: number; method: string; path: string; headers: Record<string, string>; body: ArrayBuffer | null }
  | { type: "cancel"; id: number };

export type FromWorker =
  | { type: "progress"; loaded: number; total: number }
  | { type: "ready"; login: DemoLogin }
  | { type: "failed"; message: string }
  | { type: "head"; id: number; status: number; headers: Record<string, string> }
  | { type: "chunk"; id: number; data: ArrayBuffer }
  | { type: "end"; id: number };

export interface DemoLogin {
  device_key: string;
  login: Schemas["LoginResult"];
}

/** The parts of a Worker used here. */
export interface WorkerLike {
  onmessage: ((e: { data: FromWorker }) => void) | null;
  onerror: ((e: unknown) => void) | null;
  postMessage(message: ToWorker, transfer?: ArrayBuffer[]): void;
}

interface Waiting {
  head(status: number, headers: Record<string, string>): void;
  chunk(data: ArrayBuffer): void;
  end(): void;
  fail(err: unknown): void;
}

/** connectWorker resolves when the worker is ready to answer requests.
 *  onFailure hears of a failure at any time, also after that. */
export function connectWorker(
  worker: WorkerLike,
  onProgress: (loaded: number, total: number) => void,
  onFailure: (message: string) => void = () => {},
): Promise<{ transport: Transport; login: DemoLogin }> {
  const waiting = new Map<number, Waiting>();
  let lastID = 0;

  const transport: Transport = async (path, init) => {
    const signal = init.signal;
    signal?.throwIfAborted();
    // A Request works out the body's bytes and its content type.
    const req = new Request(new URL(path, "http://demo.invalid"), { method: init.method, headers: init.headers, body: init.body });
    const body = init.body ? await req.arrayBuffer() : null;
    signal?.throwIfAborted();
    const id = ++lastID;

    return new Promise<Response>((resolve, reject) => {
      let stream: ReadableStreamDefaultController<Uint8Array> | null = null;
      let answered = false;
      const done = () => {
        waiting.delete(id);
        signal?.removeEventListener("abort", abort);
      };
      const cancel = () => {
        done();
        worker.postMessage({ type: "cancel", id });
      };
      const fail = (err: unknown) => {
        done();
        if (answered) stream?.error(err);
        else reject(err);
      };
      const abort = () => {
        cancel();
        fail(new DOMException("The request was stopped.", "AbortError"));
      };
      signal?.addEventListener("abort", abort, { once: true });

      waiting.set(id, {
        head(status, headers) {
          answered = true;
          const empty = status === 204 || status === 304;
          const reply = empty ? null : new ReadableStream<Uint8Array>({ start: (c) => void (stream = c), cancel });
          resolve(new Response(reply, { status, headers }));
        },
        chunk: (data) => stream?.enqueue(new Uint8Array(data)),
        end() {
          done();
          stream?.close();
        },
        fail,
      });
      worker.postMessage(
        { type: "request", id, method: req.method, path, headers: Object.fromEntries(req.headers), body },
        body ? [body] : [],
      );
    });
  };

  return new Promise((resolve, reject) => {
    const failed = (message: string) => {
      for (const w of [...waiting.values()]) w.fail(new TypeError(message));
      onFailure(message);
      reject(new Error(message));
    };
    worker.onerror = () => failed("the demo's worker stopped");
    worker.onmessage = ({ data }) => {
      switch (data.type) {
        case "progress":
          onProgress(data.loaded, data.total);
          break;
        case "ready":
          resolve({ transport, login: data.login });
          break;
        case "failed":
          failed(data.message);
          break;
        case "head":
          waiting.get(data.id)?.head(data.status, data.headers);
          break;
        case "chunk":
          waiting.get(data.id)?.chunk(data.data);
          break;
        case "end":
          waiting.get(data.id)?.end();
          break;
      }
    };
  });
}
