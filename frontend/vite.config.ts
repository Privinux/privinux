import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [tailwindcss(), reactRouter()],
  resolve: { tsconfigPaths: true },
  server: {
    port: 5173,
    // The production frontend container proxies /api to the backend.
    // The dev server does the same, so the browser always talks to one origin.
    proxy: {
      "/api": {
        target: process.env.PRIVINUX_API ?? "http://localhost:8080",
        changeOrigin: false,
      },
    },
  },
});
