import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [tailwindcss(), reactRouter()],
  resolve: { tsconfigPaths: true },
  // Pre-bundle these at startup. Otherwise Vite finds them on first use and
  // reloads the page in the middle of a flow.
  optimizeDeps: {
    include: ["@base-ui/react/alert-dialog", "@base-ui/react/dialog", "@base-ui/react/toast", "@base-ui/react/tooltip", "lucide-react", "qrcode"],
  },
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
