import type { Config } from "@react-router/dev/config";

// SPA mode: no Node server in production. Only the landing page is prerendered
// to static HTML at build time; every other path loads the SPA fallback.
export default {
  appDirectory: "src",
  ssr: false,
  prerender: ["/"],
} satisfies Config;
