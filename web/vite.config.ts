import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import { tanstackRouter } from "@tanstack/router-plugin/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

// In development the Go server (`go run ./cmd/fasttrack serve`) answers /api and Vite forwards it there; in
// production the server serves this build itself (server/internal/webui).
const api = process.env.FASTTRACK_API_URL ?? "http://127.0.0.1:8080"

export default defineConfig({
  plugins: [tanstackRouter({ target: "react", autoCodeSplitting: true }), react(), tailwindcss()],
  resolve: {
    alias: {
      "@": resolve(import.meta.dirname, "./src"),
    },
  },
  server: {
    proxy: {
      "/api": api,
    },
  },
})
