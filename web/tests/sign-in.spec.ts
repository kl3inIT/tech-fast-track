import { expect, test, type Page, type TestInfo } from "@playwright/test"

import { adminEmails, grantAdmin, issueCode } from "./fasttrack.ts"

// Screenshots for the pull request, one per screen and state, named by the project (desktop or phone).
async function shot(page: Page, info: TestInfo, name: string) {
  await page.screenshot({ path: `test-results/screens/${info.project.name}-${name}.png`, fullPage: true })
}

function uniqueEmail(info: TestInfo, who: string) {
  return `${who}.${info.project.name}.${Date.now()}@example.com`
}

async function enterCode(page: Page, email: string) {
  await page.getByLabel("Email").fill(email)
  await page.getByRole("button", { name: "Gửi mã" }).click()
  // No email provider in the tests: the page asks for a code an operator issued.
  await expect(page.getByText(`Nhập mã 6 số quản trị viên cấp cho ${email}`)).toBeVisible()
  return issueCode(email)
}

test("a guest reads the portal and sees the sign-in button", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByRole("main").getByText("Ý tưởng", { exact: true })).toBeVisible()
  await expect(page.getByRole("link", { name: "Thử thách" })).toBeVisible()
  await shot(page, info, "portal-guest")

  await page.getByRole("button", { name: "Đăng nhập" }).click()
  await expect(page).toHaveURL(/\/sign-in$/)
})

test("a member signs in with an issued code, sets their profile and signs out", async ({ page }, info) => {
  const email = uniqueEmail(info, "member")

  await page.goto("/sign-in")
  await expect(page.getByText("Nhập email công việc")).toBeVisible()
  await shot(page, info, "sign-in-email")

  const code = await enterCode(page, email)
  await shot(page, info, "sign-in-code")

  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill("000000" === code ? "111111" : "000000")
  await expect(page.getByText("Mã chưa đúng")).toBeVisible()
  await shot(page, info, "sign-in-code-wrong")

  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  await expect(page.getByText("Mã chưa đúng")).toBeHidden()
  await expect(page.getByText("Giới thiệu bạn một chút")).toBeVisible()
  await shot(page, info, "sign-in-profile")

  await page.getByLabel("Tên hiển thị").fill("Nguyễn Thị Lan")
  await page.getByLabel("Nhóm / phòng ban").fill("Nhóm Dữ liệu")
  await page.getByRole("button", { name: "Bắt đầu" }).click()

  await expect(page).toHaveURL(/\/$/)
  await page.getByRole("button", { name: "Mở menu tài khoản" }).click()
  await expect(page.getByText("Nguyễn Thị Lan")).toBeVisible()
  await expect(page.getByText("Nhóm Dữ liệu")).toBeVisible()
  await expect(page.getByRole("menuitem", { name: "Quản trị" })).toHaveCount(0)
  await shot(page, info, "portal-member-menu")

  await page.getByRole("menuitem", { name: "Đăng xuất" }).click()
  await expect(page.getByRole("button", { name: "Đăng nhập" })).toBeVisible()

  // Signed out, /admin asks for a sign-in again.
  await page.goto("/admin")
  await expect(page).toHaveURL(/\/sign-in\?redirect=/)
})

test("an admin granted on the command line signs in and reaches the admin shell", async ({ page }, info) => {
  const email = adminEmails[info.project.name as keyof typeof adminEmails]
  grantAdmin(email)

  await page.goto("/admin")
  await expect(page).toHaveURL(/\/sign-in\?redirect=%2Fadmin/)

  const code = await enterCode(page, email)
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  // A first sign-in asks for the profile; a database kept from an earlier local run goes straight on.
  await expect(page.getByText("Giới thiệu bạn một chút").or(page.getByText("Trạng thái ý tưởng"))).toBeVisible()

  if (await page.getByText("Giới thiệu bạn một chút").isVisible()) {
    await page.getByLabel("Tên hiển thị").fill("Quản trị viên")
    await page.getByRole("button", { name: "Bắt đầu" }).click()
  }

  await expect(page).toHaveURL(/\/admin$/)
  await expect(page.getByRole("main").getByText("Trạng thái ý tưởng")).toBeVisible()
  await shot(page, info, "admin-shell")

  // On a phone the sidebar is a sheet the trigger opens.
  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await expect(page.getByRole("link", { name: "Tổng quan" })).toBeVisible()
  await shot(page, info, "admin-shell-menu")
})
