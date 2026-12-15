import { defineConfig } from "@hey-api/openapi-ts"

// The typed client generated from the contract the Go server generates. CI fails when src/api/generated is stale.
export default defineConfig({
  input: "../api/openapi.yaml",
  output: "src/api/generated",
  plugins: [
    { name: "@hey-api/client-fetch", throwOnError: true },
    { name: "@hey-api/typescript" },
    { name: "@hey-api/sdk" },
    { name: "@tanstack/react-query" },
  ],
})
