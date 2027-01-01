// Per-device storage. It can be unavailable (private browsing, blocked
// site data), so every access is guarded and the app works without it.

// The browser demo makes new keys on every load, and shares its origin with
// other sites, so it keeps nothing on the device.
import { DEMO } from "./demo";

const memory = new Map<string, string>();

export function load(key: string): string | null {
  if (DEMO) return memory.get(key) ?? null;
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function save(key: string, value: string | null): void {
  if (DEMO) {
    if (value === null) memory.delete(key);
    else memory.set(key, value);
    return;
  }
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch {
    // The value holds for this page load only.
  }
}
