import { defineConfig } from "vitest/config";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import wails from "@wailsio/runtime/plugins/vite";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [svelte(), wails("./bindings")],
  test: {
    include: ["src/**/*.test.ts"],
    // Vitest blanks CSS by default; theme.test.ts reads the palettes to check their contrast, tokens.test.ts the scales.
    css: { include: [/themes\.css/, /app\.css/] },
  },
});
