// The one place the screens' API requests leave from. Normally that is the
// network; the browser demo sends them to its worker instead.

export type Transport = (path: string, init: RequestInit) => Promise<Response>;

let transport: Transport = (path, init) => fetch(path, init);

export function setTransport(t: Transport): void {
  transport = t;
}

export function request(path: string, init: RequestInit): Promise<Response> {
  return transport(path, init);
}
