// The server the browser tests run against: the production build embedded in the Go binary, as the image runs it,
// on the PostgreSQL database FASTTRACK_E2E_DATABASE_URL names (CI's service container, or compose.yaml's postgres
// locally). Its environment is shared with the tests, which run `fasttrack auth issue-code` against the same
// database to sign in without email.
import { execFileSync } from "node:child_process"
import { cpSync, mkdirSync, rmSync } from "node:fs"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const web = join(dirname(fileURLToPath(import.meta.url)), "..")
const server = join(web, "..", "server")

export const port = process.env.FASTTRACK_E2E_PORT ?? "4180"
export const binary = join(web, ".e2e", "fasttrack")
const sqlexec = join(web, ".e2e", "sqlexec")
// One admin per Playwright project, so the two projects' sign-ins do not end each other's codes. Each is made an
// admin with `fasttrack admin grant`, as an operator makes the first admin.
export const adminEmails = { desktop: "e2e.admin.desktop@example.com", phone: "e2e.admin.phone@example.com" }

export const env = {
  ...process.env,
  FASTTRACK_HTTP_ADDR: `127.0.0.1:${port}`,
  FASTTRACK_DATABASE_URL:
    process.env.FASTTRACK_E2E_DATABASE_URL ?? "postgres://fasttrack@127.0.0.1:5432/fasttrack?sslmode=disable",
  FASTTRACK_DATABASE_PASSWORD: process.env.FASTTRACK_E2E_DATABASE_PASSWORD ?? "fasttrack-local",
  // Placeholders of 32 bytes for a throwaway database, as compose.yaml's.
  FASTTRACK_EMAIL_SETTINGS_KEY: "bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1lbWFpbC1rZXk=",
  FASTTRACK_SIGN_IN_CODE_KEY: "bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1jb2RlLWtleSE=",
  FASTTRACK_GUEST_KEY: "bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1ndWVzdC1rZXk=",
  FASTTRACK_NETWORK_KEY: "bG9jYWwtZGV2ZWxvcG1lbnQtb25seS1uZXQta2V5ISE=",
  FASTTRACK_SECRETS_DIR: join(web, ".e2e", "secrets"),
  FASTTRACK_LOG_FORMAT: "text",
  // Every test posts from 127.0.0.1; the admin table's paging tests post >100 ideas and >100 reports per project,
  // and repeated runs (--repeat-each) share the same 1-hour window.
  FASTTRACK_LIMIT_IDEAS_PER_HOUR: "10000",
  FASTTRACK_LIMIT_REPORTS_PER_HOUR: "10000",
  FASTTRACK_LIMIT_PERK_SUBMISSIONS_PER_HOUR: "10000",
}

// build copies web/dist into the server's embed directory and builds the binary.
export function build() {
  const embed = join(server, "internal", "webui", "dist")
  for (const entry of ["index.html", "assets", "favicon.svg"])
    rmSync(join(embed, entry), { recursive: true, force: true })
  cpSync(join(web, "dist"), embed, { recursive: true })
  mkdirSync(env.FASTTRACK_SECRETS_DIR, { recursive: true })
  execFileSync("go", ["build", "-o", binary, "./cmd/fasttrack"], { cwd: server, stdio: "inherit" })
  execFileSync("go", ["build", "-o", sqlexec, "./internal/platform/platformtest/sqlexec"], {
    cwd: server,
    stdio: "inherit",
  })
}

// runSQL runs one statement on the tests' database, for what no API writes, such as a perk's questions the owner
// loads.
export function runSQL(statement: string, ...args: string[]) {
  execFileSync(sqlexec, [statement, ...args], {
    env: { ...env, PGPASSWORD: env.FASTTRACK_DATABASE_PASSWORD },
    stdio: "inherit",
  })
}

// seedSample adds the neutral sample challenges and ideas the feed's tests read, as a developer does with
// `fasttrack seed -sample`; on a database that has them it does nothing.
export function seedSample() {
  execFileSync(binary, ["seed", "-sample"], { env, stdio: "inherit" })
}

// issueCode prints a sign-in code for email, as an operator does with `docker exec`.
export function issueCode(email: string): string {
  return execFileSync(binary, ["auth", "issue-code", "-email", email], { env, encoding: "utf8" }).trim()
}

// grantAdmin makes email an admin, as an operator does with `docker exec`.
export function grantAdmin(email: string) {
  execFileSync(binary, ["admin", "grant", email], { env, stdio: "ignore" })
}
