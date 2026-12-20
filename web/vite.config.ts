import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

function devProxy() {
  const port = process.env.ZLIB_SERVE_PORT?.trim() || "18766";
  if (!/^[0-9]+$/.test(port) || Number(port) < 1 || Number(port) > 65535) {
    throw new Error(
      "Set ZLIB_SERVE_PORT to the running server's port (1–65535)",
    );
  }
  const target = `http://127.0.0.1:${Number(port)}`;
  return { "/api": target, "/opds": target };
}

export default defineConfig(({ command }) => ({
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  plugins: [react(), tailwindcss()],
  build: {
    // Only clean generated files. Go needs the sibling placeholder on fresh clones.
    outDir: "../internal/server/static/embedded",
    emptyOutDir: true,
    license: { fileName: "assets/licenses.txt" },
    rollupOptions: {
      output: {
        manualChunks: { react: ["react", "react-dom", "react-router-dom"] },
      },
    },
  },
  server: command === "serve" ? { proxy: devProxy() } : undefined,
}));
