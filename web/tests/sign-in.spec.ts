import { expect, test, type Page, type TestInfo } from "@playwright/test"

import { adminEmails, grantAdmin, issueCode } from "./fasttrack.ts"

// Screenshots for the pull request, one per screen and state, named by the project (desktop or phone).
async function shot(page: Page, info: TestInfo, name: string) {
  await page.screenshot({
    path: `test-results/screens/${info.project.name}-${name}.png`,
    fullPage: true,
    animations: "disabled",
  })
}

function uniqueEmail(info: TestInfo, who: string) {
  return `${who}.${info.project.name}.${Date.now()}@example.com`
}

async function enterCode(page: Page, email: string) {
  await page.getByLabel("Email của bạn").fill(email)
  await page.getByRole("button", { name: "Gửi mã" }).click()
  // No email provider in the tests: the page asks for a code an operator issued.
  await expect(page.getByText(`Nhập mã 6 số quản trị viên đưa cho ${email}`)).toBeVisible()
  return issueCode(email)
}

test("a guest reads the portal and sees the sign-in button", async ({ page }, info) => {
  await page.goto("/")
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole("heading", { name: "Có ý tưởng công nghệ? Đưa nó đi nhanh hơn." })).toBeVisible()
  await expect(page.getByRole("link", { name: "Hỏi đáp quy trình bằng tiếng Việt" })).toBeVisible()
  for (const tab of ["Ý tưởng", "Đề bài", "Perk"])
    await expect(page.getByRole("link", { name: tab, exact: true })).toBeVisible()
  await shot(page, info, "portal-guest")

  await page.getByRole("link", { name: "Đề bài", exact: true }).click()
  await expect(page.getByRole("heading", { name: "Đề bài", exact: true })).toBeVisible()
  await expect(page.getByText("Chưa có đề bài nào")).toBeVisible()
  await shot(page, info, "portal-challenges")

  await page.getByRole("link", { name: "Perk" }).click()
  await expect(page.getByText("Chưa có perk nào")).toBeVisible()

  await page.goto("/ideas/1")
  await expect(page.getByText("Không tìm thấy ý tưởng này")).toBeVisible()
  await page.getByRole("link", { name: "Tất cả ý tưởng" }).click()
  await expect(page).toHaveURL(/\/$/)

  await page.getByRole("button", { name: "Đăng nhập" }).click()
  await expect(page).toHaveURL(/\/sign-in\?redirect=%2F$/)
})

test("a member signs in from a page, skips the profile once and returns to that page", async ({ page }, info) => {
  const email = uniqueEmail(info, "member")

  await page.goto("/challenges")
  await page.getByRole("button", { name: "Đăng nhập" }).click()
  await expect(page).toHaveURL(/\/sign-in\?redirect=%2Fchallenges$/)
  await expect(page.getByText("Đăng nhập không bắt buộc.")).toBeVisible()
  await shot(page, info, "sign-in-email")

  const code = await enterCode(page, email)
  // The six slots fill the form's width, centred under the text, as shadcn's otp-03 block.
  const button = await page.getByRole("button", { name: "Đăng nhập" }).boundingBox()
  const slots = page.locator('[data-slot="input-otp-slot"]')
  const first = await slots.first().boundingBox()
  const last = await slots.last().boundingBox()
  expect(first!.height).toBeGreaterThanOrEqual(48)
  expect(Math.abs(first!.x - button!.x)).toBeLessThanOrEqual(1)
  expect(Math.abs(last!.x + last!.width - (button!.x + button!.width))).toBeLessThanOrEqual(1)
  await shot(page, info, "sign-in-code")

  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill("000000" === code ? "111111" : "000000")
  await expect(page.getByText("Mã chưa đúng")).toBeVisible()
  await shot(page, info, "sign-in-code-wrong")

  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  await expect(page.getByText("Mã chưa đúng")).toBeHidden()
  await expect(page.getByText("Giới thiệu bạn một chút")).toBeVisible()
  await shot(page, info, "sign-in-profile")

  await page.getByRole("button", { name: "Bỏ qua" }).click()
  await expect(page).toHaveURL(/\/challenges$/)
  await page.getByRole("button", { name: "Mở menu tài khoản" }).click()
  await expect(page.getByText(email).first()).toBeVisible()
  await expect(page.getByRole("menuitem", { name: "Quản trị" })).toHaveCount(0)
  await shot(page, info, "portal-member-menu")

  await page.getByRole("menuitem", { name: "Đăng xuất" }).click()
  await expect(page.getByRole("button", { name: "Đăng nhập" })).toBeVisible()

  // The profile step was offered once: the next sign-in goes straight back.
  await page.getByRole("button", { name: "Đăng nhập" }).click()
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(await enterCode(page, email))
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByText("Giới thiệu bạn một chút")).toHaveCount(0)

  await page.getByRole("button", { name: "Mở menu tài khoản" }).click()
  await page.getByRole("menuitem", { name: "Đăng xuất" }).click()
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
  await expect(page.getByText("Giới thiệu bạn một chút").or(page.getByText("Trang này đang được làm."))).toBeVisible()

  if (await page.getByText("Giới thiệu bạn một chút").isVisible()) {
    await page.getByLabel("Tên hiển thị").fill("Quản trị viên")
    await page.getByRole("button", { name: "Bắt đầu" }).click()
  }

  await expect(page).toHaveURL(/\/admin\/ideas$/)
  await expect(page.getByRole("main").getByText("Trang này đang được làm.")).toBeVisible()
  await shot(page, info, "admin-shell")

  // On a phone the sidebar is a sheet the trigger opens.
  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  for (const item of ["Ý tưởng", "Báo cáo", "Đề bài", "Cài đặt trang"])
    await expect(page.getByRole("link", { name: item, exact: true })).toBeVisible()
  await shot(page, info, "admin-shell-menu")
})

test("sign-in follows a dark system theme", async ({ page }, info) => {
  await page.emulateMedia({ colorScheme: "dark" })
  await page.goto("/sign-in")
  await expect(page.getByText("Đăng nhập không bắt buộc.")).toBeVisible()
  await shot(page, info, "sign-in-email-dark")
})
