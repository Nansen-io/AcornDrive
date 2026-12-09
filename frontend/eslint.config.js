// Flat config for ESLint 10, which no longer reads .eslintrc files. It carries over the rules
// of the old .eslintrc.json one for one: Vue 3 essential, eslint:recommended, the Vue
// TypeScript setup (plain <script> blocks stay JavaScript) and the vue-i18n checks. Where a
// newer ESLint or plugin changed a default, the old behaviour is set back below, so the
// upgrade changes the tools and not what they check.
import js from "@eslint/js";
import pluginVue from "eslint-plugin-vue";
import vueI18n from "@intlify/eslint-plugin-vue-i18n";
import { withVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import globals from "globals";

export default withVueTs(
  { scriptLangs: ["ts", "js"], rootDir: import.meta.dirname },
  {
    // ESLint 8 with `--ext .js,.vue,.ts` never linted the locale JSON, so no-unused-keys
    // (which reports in en.json) never ran. The flat vue-i18n preset lints JSON and YAML,
    // which would switch it on for the first time; keep the old file set.
    ignores: ["**/*.json", "**/*.json5", "**/*.yaml", "**/*.yml"],
  },
  pluginVue.configs["flat/essential"],
  js.configs.recommended,
  vueTsConfigs.base,
  // Only its rules, on TypeScript files. Passed whole, withVueTs would also apply it to .vue
  // files, which v13 never did (no-var, prefer-const and others).
  {
    name: "typescript-eslint/eslint-recommended (TypeScript files)",
    files: ["**/*.ts", "**/*.tsx", "**/*.mts", "**/*.cts"],
    rules: vueTsConfigs.eslintRecommended[0].rules,
  },
  vueI18n.configs.recommended,
  {
    linterOptions: {
      // ESLint 8 did not report unused eslint-disable comments.
      reportUnusedDisableDirectives: "off",
    },
    languageOptions: {
      ecmaVersion: "latest",
      sourceType: "module",
      globals: {
        ...globals.node,
      },
    },
    settings: {
      "vue-i18n": {
        localeDir: "./src/i18n/en.json",
        messageSyntaxVersion: "^11.0.0",
      },
    },
    rules: {
      "no-unreachable": "off",
      // ESLint 9 started checking caught errors by default; ESLint 8 did not.
      "no-unused-vars": ["error", { caughtErrors: "none" }],
      // Added to eslint:recommended in ESLint 10.
      "no-useless-assignment": "off",
      // vue-i18n rules:
      // This rule will check if the key used in $t() exists in your locale messages.
      // The localeDir setting above points to en.json as the single source of truth.
      "@intlify/vue-i18n/no-missing-keys": "error",
      // Check for unused keys in en.json (keys that exist but are never used in code)
      "@intlify/vue-i18n/no-unused-keys": [
        "error",
        {
          src: "./src",
          extensions: [".js", ".vue", ".ts"],
        },
      ],
      "@intlify/vue-i18n/no-raw-text": [
        "error",
        {
          ignoreNodes: ["i", "v-icon"],
        },
      ],
      // If you have your sync script, you might not need this one for other locales.
      "@intlify/vue-i18n/no-missing-keys-in-other-locales": "off",
      "vue/multi-word-component-names": "off",
      "vue/no-mutating-props": [
        "error",
        {
          shallowOnly: true,
        },
      ],
    },
  },
  {
    // What @vue/eslint-config-typescript 13 switched off for TypeScript and Vue files.
    files: ["**/*.ts", "**/*.cts", "**/*.mts", "**/*.tsx", "**/*.vue"],
    rules: {
      "no-unused-vars": "off",
      "no-undef": "off",
      // typescript-eslint 8 checks caught errors by default; the version v13 used did not.
      "@typescript-eslint/no-unused-vars": ["warn", { caughtErrors: "none" }],
    },
  },
  {
    // eslint-plugin-vue 10 counts <search> as an HTML element, so it reports the header's
    // Search component as a reserved name and as unused. Vue itself (3.5.47) does not treat
    // <search> as native and still renders the component, so nothing changes at runtime.
    files: ["src/components/Search.vue", "src/views/bars/Default.vue"],
    rules: {
      "vue/no-reserved-component-names": "off",
      "vue/no-unused-components": "off",
    },
  },
);
