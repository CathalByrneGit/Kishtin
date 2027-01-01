import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

// The kit-ui source lives in vendor/kit-ui (a git submodule) and is linked
// into node_modules. Its imports resolve from this app's node_modules, so
// there is one copy of Svelte and the icon set.
export default defineConfig(({ mode }) => {
  // The browser demo is published under a folder of the docs site, beside
  // the WebAssembly that `make demo-wasm` has already put in dist-demo.
  const demo = mode === "demo";
  return {
    base: demo ? "./" : "/",
    define: { __DEMO_VERSION__: JSON.stringify(encodeURIComponent(process.env.VERSION ?? "dev")) },
    // The demo cannot be installed as an app: there is nothing at "/".
    plugins: [svelte(), demo && { name: "no-manifest", transformIndexHtml: (html: string) => html.replace(/\s*<link rel="manifest"[^>]*>/, "") }],
    resolve: {
      dedupe: ["svelte", "@lucide/svelte", "dompurify", "marked", "shiki", "@videojs/html"],
    },
    build: {
      outDir: demo ? "dist-demo" : "dist",
      emptyOutDir: !demo,
      sourcemap: false,
    },
    server: {
      port: 5173,
      proxy: { "/api": "http://127.0.0.1:8080" },
    },
  };
});
