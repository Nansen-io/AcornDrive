import fs from "node:fs";
import path from "node:path";
import { defineConfig, type Plugin } from "vite";
import vue from "@vitejs/plugin-vue";
import VueI18nPlugin from "@intlify/unplugin-vue-i18n/vite";
import { compression } from "vite-plugin-compression2";
import checker from "vite-plugin-checker";
// From upstream: Vite 8 minifies CSS with Lightning CSS, which rejects the Go template
// placeholders in index.html's <style> blocks, so those blocks skip Vite's CSS step.
import protectTemplateStyles from "./scripts/vite-protect-template-styles.ts";

const isDevBuild = process.env.DEV_BUILD === "true";

// pdfjs 6 loads its JBIG2/CCITT and JPEG 2000 decoders from `wasmUrl` by fixed file names,
// so they are copied unhashed into assets/pdfjs-wasm/, beside the worker (PdfViewer.vue).
// Only the JavaScript versions: the static files' CSP does not allow WebAssembly.
const pdfjsDecoders = ["jbig2_nowasm_fallback.js", "openjpeg_nowasm_fallback.js"];
function pdfjsWasmDir(): Plugin {
  return {
    name: "pdfjs-wasm-dir",
    generateBundle() {
      const dir = path.resolve(__dirname, "node_modules/pdfjs-dist/wasm");
      for (const name of pdfjsDecoders) {
        this.emitFile({
          type: "asset",
          fileName: `assets/pdfjs-wasm/${name}`,
          source: fs.readFileSync(path.join(dir, name)),
        });
      }
    },
  };
}

const plugins = [
  ...protectTemplateStyles(),
  vue(),
  pdfjsWasmDir(),
  VueI18nPlugin({
    include: [path.resolve(__dirname, "./src/i18n/**/*.json")],
  }),
  // Only compress in production builds
  !isDevBuild && compression({
    // v2 also writes Brotli by default; the server only serves .gz (static.go).
    algorithms: ["gzip"],
    include: /\.(js|woff2|woff)(\?.*)?$/i,
    deleteOriginalAssets: true,
  }),
  // Disable checker in watch mode to prevent task failures
  !isDevBuild && checker({
    typescript: false, // Disable redundant check
    vueTsc: {
      tsconfigPath: "./tsconfig.json",
    },
    eslint: {
      lintCommand: 'eslint "./src/**/*.{js,vue,ts}"',
    },
  }),
].filter(Boolean);

const resolve = {
  alias: {
    "@": path.resolve(__dirname, "src"),
  },
};

// https://vitejs.dev/config/
export default defineConfig(({ command }) => {
  return {
    plugins,
    resolve,
    base: "",
    build: {
      // Optimize for watch mode stability
      watch: isDevBuild ? {
        // Add buildDelay to batch multiple changes
        buildDelay: 500,
      } : null,
      chunkSizeWarningLimit: 5000,
      // Vite 6's default ('modules'). Vite 8's default drops browsers older than Chrome 111
      // and Safari 16.4, such as iPhones that cannot update past iOS 15.
      target: ["es2020", "edge88", "firefox78", "chrome87", "safari14"],
      // Vite 8 minifies CSS with Lightning CSS by default, which merges normalize.css's
      // deliberate "monospace, monospace" into "monospace" and so shrinks every <pre> and
      // <code>. esbuild, which Vite 6 used, keeps it.
      cssMinify: "esbuild",
      rollupOptions: {
        input: {
          index: path.resolve(__dirname, "./public/index.html"),
        },
        output: {
          manualChunks: (id) => {
            if (id.includes("i18n/")) {
              return "i18n";
            }
          },
        },
        // Better error handling in watch mode
        onwarn(warning, warn) {
          // Suppress certain warnings in dev mode
          if (isDevBuild && warning.code === 'UNUSED_EXTERNAL_IMPORT') {
            return;
          }
          warn(warning);
        },
      },
    },
    experimental: {
      renderBuiltUrl(filename, { hostType }) {
        if (hostType === "js") {
          // Use relative paths instead of runtime function
          return { relative: true };
        } else if (hostType === "html") {
          return `{{ .htmlVars.staticURL }}/${filename}`;
        } else {
          return { relative: true };
        }
      },
    },
    test: {
      globals: true,
      include: ["src/**/*.test.js"],
      exclude: ["src/**/*.vue"],
      environment: "jsdom",
      setupFiles: "tests/mocks/setup.js",
    },
  };
});
