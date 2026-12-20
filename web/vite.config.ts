import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const apiPort = process.env.BIGRAG_API_PORT ?? "4001";
const server = { target: `http://127.0.0.1:${apiPort}`, changeOrigin: false };

export default defineConfig({
  plugins: [
    tanstackRouter({
      target: "react",
      routesDirectory: "./routes",
      generatedRouteTree: "./routeTree.gen.ts",
      autoCodeSplitting: true
    }),
    react(),
    tailwindcss()
  ],
  resolve: {
    alias: { "@": fileURLToPath(new URL(".", import.meta.url)) }
  },
  server: {
    proxy: {
      "/v1": server,
      "/live": { ...server, ws: true },
      "/health": server,
      "/up": server,
      "^/mcp(/|\\?|$)": server
    }
  },
  build: { outDir: "dist" }
});
