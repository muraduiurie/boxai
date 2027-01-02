import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

export default tseslint.config(
  {
    ignores: ["**/dist/**", "**/node_modules/**", "**/*.d.ts", "**/.astro/**", "vision/**", "data/**"],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    // Build configuration runs in Node.
    files: ["**/*.config.{js,mjs,ts}"],
    languageOptions: { globals: { process: "readonly" } },
  },
  {
    files: ["apps/web/**/*.{ts,tsx}"],
    plugins: { "react-hooks": reactHooks },
    rules: reactHooks.configs.recommended.rules,
  },
);
