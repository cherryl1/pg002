import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwind from "@tailwindcss/vite";
export default defineConfig({
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes("/zrender/")) return "renderer";
          if (id.includes("/echarts/")) return "charts";
        },
      },
    },
  },
  plugins: [vue(), tailwind()],
  server: {
    proxy: { "/api": process.env.PG002_API_TARGET || "http://127.0.0.1:8080" },
  },
});
