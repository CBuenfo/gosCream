import { defineConfig, globalIgnores } from "eslint/config"
import nextVitals from "eslint-config-next/core-web-vitals"
import nextTs from "eslint-config-next/typescript"
import queryPlugin from "@tanstack/eslint-plugin-query"
import prettierPlugin from "eslint-plugin-prettier"
import prettierConfig from "eslint-config-prettier"

export default defineConfig([
  ...nextVitals,
  ...nextTs,

  {
    plugins: {
      "@tanstack/query": queryPlugin,
      prettier: prettierPlugin,
    },

    rules: {
      "prettier/prettier": "warn",
      "@tanstack/query/exhaustive-deps": "warn",
      "@tanstack/query/no-unstable-deps": "warn",
      "@tanstack/query/stable-query-client": "error",
    },
  },

  prettierConfig,

  globalIgnores([
    ".next/**",
    "node_modules/**",
    "out/**",
    "build/**",
    "dist/**",
    "coverage/**",
    "next-env.d.ts",
  ]),
])
