// ESLint flat config for the web, admin and agent apps. The rules start small
// on purpose: correctness rules from TypeScript ESLint and the JS core set, no
// stylistic rules (Prettier owns formatting). Add rules when code is ready.
import js from "@eslint/js";
import tseslint from "typescript-eslint";
import globals from "globals";
import reactHooks from "eslint-plugin-react-hooks";

export default tseslint.config(
  {
    ignores: [
      "**/node_modules/**",
      "**/.next/**",
      "**/dist/**",
      "**/out/**",
      "**/coverage/**",
      "apps/android/**",
      "assets/**",
      "packages/contracts/**",
    ],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: [
      "apps/web/**/*.{ts,tsx}",
      "apps/admin/**/*.{ts,tsx}",
      "apps/agent/src/**/*.ts",
      "apps/agent/scripts/**/*.{js,mjs,ts}",
    ],
    languageOptions: {
      globals: { ...globals.browser, ...globals.node },
    },
    plugins: { "react-hooks": reactHooks },
    rules: {
      // Pages use `any` for API rows today; keep it visible but not fatal.
      "@typescript-eslint/no-explicit-any": "off",
      // An empty catch block is a normal way to ignore a failed refresh here;
      // an empty if/for/while block is still an error.
      "no-empty": ["error", { allowEmptyCatch: true }],
      "@typescript-eslint/no-unused-vars": [
        "error",
        { argsIgnorePattern: "^_", varsIgnorePattern: "^_" },
      ],
      // Hook rules matter for React correctness. A deliberate one-time load
      // carries a disable comment with the reason.
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "error",
      // Prefer const and no var; both catch real bugs.
      "prefer-const": "error",
      "no-var": "error",
    },
  },
);
