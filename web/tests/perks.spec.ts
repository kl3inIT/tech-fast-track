import { expect, test, type Page } from "@playwright/test"
import { join } from "node:path"

import { grantAdmin } from "./fasttrack.ts"
import { enterCode, shot, signInByApi, uniqueEmail } from "./support.ts"

const logo = join(import.meta.dirname, "fixtures", "logo.png")
const perksApi = "**/api/perks"

async function finishSignIn(page: Page, code: string) {
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  const profile = page.getByText("Giới thiệu bạn một chút")
  await expect(profile.or(page.getByRole("heading", { name: "Perk cho ý tưởng của bạn" }))).toBeVisible()
  if (await profile.isVisible()) await page.getByRole("button", { name: "Bỏ qua" }).click()
}

function card(page: Page, name: string) {
  return page.getByTestId("perk-card").filter({ hasText: name })
}

test("a guest is sent to sign-in on Xin perk, comes back and requests a perk for an idea", async ({ page }, info) => {
  const perkName = "Giờ tư vấn kỹ thuật"

  await page.goto("/perks")
  await expect(page.getByRole("heading", { name: "Perk cho ý tưởng của bạn" })).toBeVisible()
  await expect(page.getByTestId("featured-perk")).toBeVisible()
  await expect(page.getByRole("button", { name: "Yêu cầu của tôi" })).toHaveCount(0)
  await shot(page, info, "perks-grid")

  // The category filter keeps the perks of one category.
  await page.getByRole("button", { name: "Tư vấn", exact: true }).click()
  await expect(page).toHaveURL(/category=/)
  await expect(card(page, perkName)).toBeVisible()
  await expect(page.getByTestId("perk-card")).toHaveCount(1)
  await shot(page, info, "perks-category")

  await card(page, perkName).getByRole("button", { name: "Xin perk" }).click()
  await expect(page).toHaveURL(/\/sign-in\?.*reason=perk/)
  await expect(page.getByText("Đăng nhập để xin perk")).toBeVisible()
  await shot(page, info, "perks-sign-in")

  const email = uniqueEmail(info, "perk.member")
  await finishSignIn(page, await enterCode(page, email))

  // Back on the perks page, the perk's dialog is open.
  await expect(page).toHaveURL(/\/perks\?perk=/)
  const dialog = page.getByRole("dialog")
  await expect(dialog.getByRole("heading", { name: perkName })).toBeVisible()
  await expect(dialog.getByText("Cách nhận")).toBeVisible()
  await dialog.getByLabel("Dùng cho ý tưởng nào").fill("Bot gom số liệu")
  await page.getByRole("option", { name: /Bot gom số liệu bán hàng/ }).click()
  await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Hỏi cách đo số giờ tiết kiệm trước khi làm thử với 3 nhóm.")
  await shot(page, info, "perks-dialog")
  await dialog.getByRole("button", { name: "Xin perk" }).click()

  await expect(page.getByText("Đã gửi yêu cầu. Bạn sẽ nhận email khi có kết quả.")).toBeVisible()
  await expect(dialog).toBeHidden()
  await page.getByRole("button", { name: "Tất cả", exact: true }).click()
  await expect(card(page, perkName).getByRole("button", { name: "Đang xử lý" })).toBeVisible()
  await shot(page, info, "perks-pending")

  await page.getByRole("button", { name: "Yêu cầu của tôi" }).click()
  const mine = page.getByTestId("my-perk-requests")
  await expect(mine.getByText(perkName)).toBeVisible()
  await expect(mine.getByText("Đang xử lý")).toBeVisible()
  await expect(mine.getByRole("link", { name: /Bot gom số liệu bán hàng/ })).toBeVisible()
  await shot(page, info, "perks-mine")
})

test("an admin adds a featured perk with a logo, approves one request and declines another", async ({
  page,
  browser,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now() % 100000}`
  const perkName = `Gói thử máy chủ ${tok}`

  const adminEmail = `e2e.perk.admin.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await page.goto("/admin/perks")
  await finishAdminSignIn(page, await enterCode(page, adminEmail))
  await expect(page.getByRole("main").getByRole("heading", { name: "Perk", exact: true })).toBeVisible()

  await page.getByRole("button", { name: "Thêm perk" }).click()
  await page.getByLabel("Tên perk").fill(perkName)
  await page.getByLabel("Ưu đãi").fill("Miễn phí 3 tháng")
  await page.getByLabel("Nhóm").fill("Cloud & AI")
  await page.getByLabel("Mô tả ngắn").fill("Máy chủ nhỏ để chạy thử dịch vụ của bạn.")
  await page.getByLabel("Cách nhận").fill("Gửi yêu cầu\nNhận mã qua email\nNạp mã vào tài khoản")
  await page.getByRole("checkbox", { name: "Nổi bật" }).check()
  await page.getByLabel("Logo").setInputFiles(logo)
  await expect(page.getByRole("dialog").locator("img")).toBeVisible()
  await shot(page, info, "admin-perk-form")
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Đã lưu perk")).toBeVisible()
  const row = page.getByRole("row").filter({ hasText: perkName })
  await expect(row.getByText("Nổi bật")).toBeVisible()
  await expect(row.locator("img")).toBeVisible()
  await shot(page, info, "admin-perks")

  const perks = await (await page.request.get("/api/perks")).json()
  const perk = perks.items.find((p: { name: string }) => p.name === perkName)
  expect(perk.featured).toBe(true)
  expect(perk.logoUrl).toBeTruthy()

  // Two members ask for it.
  const emails = [uniqueEmail(info, "perk.approved"), uniqueEmail(info, "perk.declined")]
  for (const [i, email] of emails.entries()) {
    const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
    await signInByApi(member, email)
    const res = await member.post(`/api/perks/${perk.id}/requests`, {
      data: { purpose: `Chạy thử dịch vụ đặt lịch, nhóm ${i + 1}` },
    })
    expect(res.status(), await res.text()).toBe(201)
    await member.dispose()
  }

  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await page.getByRole("link", { name: "Yêu cầu perk", exact: true }).click()
  await expect(page.getByRole("main").getByRole("heading", { name: "Yêu cầu perk" })).toBeVisible()
  await page.getByRole("combobox", { name: "Lọc theo trạng thái" }).click()
  await page.getByRole("option", { name: "Đang xử lý" }).click()
  await expect(page).toHaveURL(/status=pending/)
  await shot(page, info, "admin-perk-requests")

  const approved = page.getByRole("row").filter({ hasText: emails[0] })
  await approved.getByRole("button", { name: "Duyệt" }).click()
  await page.getByRole("alertdialog").getByLabel("Ghi chú").fill("Mã gửi qua email trong tuần này")
  await shot(page, info, "admin-perk-approve")
  await page.getByRole("alertdialog").getByRole("button", { name: "Duyệt" }).click()
  await expect(page.getByText("Đã duyệt yêu cầu")).toBeVisible()

  const declined = page.getByRole("row").filter({ hasText: emails[1] })
  await declined.getByRole("button", { name: "Từ chối" }).click()
  await page.getByRole("alertdialog").getByLabel("Ghi chú").fill("Đợt này đã hết suất")
  await page.getByRole("alertdialog").getByRole("button", { name: "Từ chối" }).click()
  await expect(page.getByText("Đã từ chối yêu cầu")).toBeVisible()
  await expect(page.getByRole("row").filter({ hasText: emails[0] })).toHaveCount(0)

  await page.getByRole("combobox", { name: "Lọc theo trạng thái" }).click()
  await page.getByRole("option", { name: "Mọi trạng thái" }).click()
  await expect(page.getByRole("row").filter({ hasText: emails[1] }).getByText("Bị từ chối")).toBeVisible()
  await shot(page, info, "admin-perk-requests-decided")

  // Each member reads the outcome and the note.
  for (const [email, status, note] of [
    [emails[0], "Đã duyệt", "Mã gửi qua email trong tuần này"],
    [emails[1], "Bị từ chối", "Đợt này đã hết suất"],
  ] as const) {
    const context = await browser.newContext({ baseURL: info.project.use.baseURL, viewport: info.project.use.viewport })
    await signInByApi(context.request, email)
    const memberPage = await context.newPage()
    await memberPage.goto("/perks?view=mine")
    const mine = memberPage.getByTestId("my-perk-requests")
    await expect(mine.getByText(status)).toBeVisible()
    await expect(mine.getByText(`Ghi chú: ${note}`)).toBeVisible()
    await shot(memberPage, info, status === "Đã duyệt" ? "perks-mine-approved" : "perks-mine-declined")
    if (status === "Đã duyệt") {
      await memberPage.goto("/perks")
      // Both projects feature a perk of their own, so this one is the banner or a card.
      await expect(
        memberPage
          .locator('[data-testid="featured-perk"], [data-testid="perk-card"]')
          .filter({ hasText: perkName })
          .getByRole("button", { name: "Đã duyệt" }),
      ).toBeVisible()
      await shot(memberPage, info, "perks-featured")
    }
    await context.close()
  }
})

async function finishAdminSignIn(page: Page, code: string) {
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  const profile = page.getByText("Giới thiệu bạn một chút")
  await expect(profile.or(page.getByRole("heading", { name: "Perk", exact: true }))).toBeVisible()
  if (await profile.isVisible()) {
    await page.getByLabel("Tên hiển thị").fill("Quản trị viên")
    await page.getByRole("button", { name: "Bắt đầu" }).click()
  }
}

test("the perks page shows skeleton cards while it loads, and its empty states", async ({ page }, info) => {
  await page.route(perksApi, async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 4000))
    await route.continue()
  })
  await page.goto("/perks")
  await expect(page.getByTestId("perk-card")).toHaveCount(0)
  await shot(page, info, "perks-loading")

  await page.unroute(perksApi)
  // Production starts with no perks.
  await page.route(perksApi, (route) => route.fulfill({ json: { items: [], categories: [] } }))
  await page.goto("/perks")
  await expect(page.getByText("Chưa có perk nào. Bạn quay lại sau nhé.")).toBeVisible()
  await shot(page, info, "perks-empty")
  await page.unroute(perksApi)

  await page.goto("/perks")
  await page.getByLabel("Tìm perk").fill("không có perk này")
  await expect(page.getByText("Không tìm thấy perk nào khớp.")).toBeVisible()
  await shot(page, info, "perks-empty-search")

  await signInByApi(page.request, uniqueEmail(info, "perk.none"))
  await page.goto("/perks?view=mine")
  await expect(page.getByText("Bạn chưa xin perk nào.")).toBeVisible()
  await shot(page, info, "perks-mine-empty")
})
