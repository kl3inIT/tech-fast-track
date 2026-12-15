import { spawn } from "node:child_process"

import { binary, build, env, seedSample } from "./fasttrack.ts"

build()
seedSample()
const child = spawn(binary, ["serve"], { env, stdio: "inherit" })
for (const signal of ["SIGINT", "SIGTERM"] as const) process.on(signal, () => child.kill(signal))
child.on("exit", (code) => process.exit(code ?? 0))
