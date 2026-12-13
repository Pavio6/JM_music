import ts from "typescript-eslint";
import hooks from "eslint-plugin-react-hooks";
export default [
  { ignores: ["**/dist/**", "**/schema.ts"] },
  ...ts.configs.recommended,
  {
    files: ["**/*.tsx", "**/*.ts"],
    plugins: { "react-hooks": hooks },
    rules: {
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "error",
    },
  },
];
