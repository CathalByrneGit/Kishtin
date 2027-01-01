// Where the app's page is kept in the address bar. Normally it is the path.
// The browser demo is static files under one address, so there the page is
// after the #, and reloading or following a link works.

export interface Place {
  path: string;
  search: string;
}

export function readAddress(loc: { pathname: string; search: string; hash: string }, demo: boolean): Place {
  if (!demo) return { path: loc.pathname, search: loc.search };
  if (!loc.hash.startsWith("#/")) return { path: "/", search: "" };
  const page = loc.hash.slice(1);
  const q = page.indexOf("?");
  return q < 0 ? { path: page, search: "" } : { path: page.slice(0, q), search: page.slice(q) };
}

export function writeAddress(path: string, search: string, demo: boolean): string {
  return `${demo ? "#" : ""}${path}${search}`;
}
