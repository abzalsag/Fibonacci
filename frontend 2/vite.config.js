import tailwindcss from "@tailwindcss/vite";
import { defineConfig, loadEnv } from "vite";
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const proxy = {
    "/api/": {
      target: env.API_BASE_URL || "http://127.0.0.1:8089",
      changeOrigin: true,
    },
  };
  return { plugins: [tailwindcss()], server: { proxy }, preview: { proxy } };
});
