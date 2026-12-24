import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import { parse } from "yaml";
import { defineConfig } from "vitest/config";

// The exclusion list is shared with the backend: coverage-exclusions.yml in the repo root.
const exclusionsFile = fileURLToPath(
  new URL("../coverage-exclusions.yml", import.meta.url),
);
const { frontend = [] } = parse(readFileSync(exclusionsFile, "utf8")) as {
  frontend?: { pattern: string; reason: string }[];
};

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./vitest.setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
    coverage: {
      provider: "v8",
      include: ["src/**/*.{ts,tsx}"],
      exclude: ["src/**/*.test.{ts,tsx}", ...frontend.map((e) => e.pattern)],
      thresholds: {
        lines: 100,
        statements: 100,
        functions: 100,
        branches: 100,
      },
    },
  },
});
