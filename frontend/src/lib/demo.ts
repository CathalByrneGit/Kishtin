// DEMO is true in the browser demo build, where Kishtin runs inside the page
// and there is no server. Vite replaces it, so the normal app carries none of
// the demo's code.
export const DEMO: boolean = import.meta.env.MODE === "demo";
