import { defineConfig } from "vitest/config";
import vue from "@vitejs/plugin-vue";

declare const process: { cwd(): string };

const motionVue = process.cwd() + "/node_modules/@motionone/vue/dist/motion-vue.esm.js";

export default defineConfig({
  plugins: [vue()],
  base: "/DiviSmart/",
  resolve: {
    alias: {
      // O pacote publica o ESM e aponta o "main" para um CJS que não vem no tarball.
      // O build do Vite acha o ESM; o Vitest, no ambiente de teste, não.
      "@motionone/vue": motionVue,
    },
  },
  test: {
    environment: "jsdom",
    include: ["tests/**/*.{test,spec}.{js,ts}"],
    globals: false,
    coverage: {
      provider: "v8",
      reporter: ["text", "html"],
      include: ["src/**/*.{js,ts,vue}"],
    },
  },
});
