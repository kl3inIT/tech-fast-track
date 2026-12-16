import { expect, type APIRequestContext, type Page, type TestInfo } from "@playwright/test"

import { issueCode } from "./fasttrack.ts"

// Screenshots for the pull request, one per screen and state, named by the project (desktop or phone).
export async function shot(page: Page, info: TestInfo, name: string) {
  await page.screenshot({
    path: `test-results/screens/${info.project.name}-${name}.png`,
    fullPage: true,
    animations: "disabled",
  })
}

export function uniqueEmail(info: TestInfo, who: string) {
  return `${who}.${info.project.name}.${Date.now()}@example.com`
}

export async function enterCode(page: Page, email: string) {
  await page.getByLabel("Email của bạn").fill(email)
  await page.getByRole("button", { name: "Gửi mã" }).click()
  // No email provider in the tests: the page asks for a code an operator issued.
  await expect(page.getByText(`Nhập mã 6 số quản trị viên đưa cho ${email}`)).toBeVisible()
  return issueCode(email)
}

// signInByApi signs email in on request's cookie jar (a page's own `page.request` shares the page's), with a code an
// operator issued, as the web does.
export async function signInByApi(request: APIRequestContext, email: string) {
  const code = issueCode(email)
  const res = await request.post("/api/auth/sessions", { data: { email, code, session: "cookie" } })
  expect(res.status(), await res.text()).toBe(201)
}

// signInAdminByApi signs an admin in and gives them the display name the profile step would ask for.
export async function signInAdminByApi(request: APIRequestContext, email: string) {
  await signInByApi(request, email)
  const res = await request.put("/api/accounts/me", { data: { displayName: "Quản trị viên", team: "" } })
  expect(res.ok(), await res.text()).toBe(true)
}
