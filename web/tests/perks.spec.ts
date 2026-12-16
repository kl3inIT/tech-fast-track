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
    await memberPage.goto("/perks")
    // Both projects feature a perk of their own, so this one is the banner or a card.
    const offered = memberPage
      .locator('[data-testid="featured-perk"], [data-testid="perk-card"]')
      .filter({ hasText: perkName })
    if (status === "Đã duyệt") {
      // An approved perk is granted: it shows its state and is not asked for again.
      await expect(offered.getByRole("button", { name: "Đã duyệt" })).toBeVisible()
      await expect(offered.getByRole("button", { name: /Xin perk|Xin lại/ })).toHaveCount(0)
      await shot(memberPage, info, "perks-featured")
      await offered.getByRole("button", { name: "Đã duyệt" }).click()
      const dialog = memberPage.getByRole("dialog")
      await expect(dialog.getByText(`Ghi chú: ${note}`)).toBeVisible()
      await expect(dialog.getByRole("button", { name: /Xin perk|Xin lại/ })).toHaveCount(0)
    } else {
      // A declined one may be asked for again.
      await expect(offered.getByText("Bị từ chối")).toBeVisible()
      await shot(memberPage, info, "perks-declined")
      await offered.getByRole("button", { name: "Xin lại" }).click()
      const dialog = memberPage.getByRole("dialog")
      await expect(dialog.getByText(`Ghi chú: ${note}`)).toBeVisible()
      await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Chạy thử lại với nhóm nhỏ hơn trong đợt sau.")
      await shot(memberPage, info, "perks-request-again")
      await dialog.getByRole("button", { name: "Xin lại" }).click()
      await expect(memberPage.getByText("Đã gửi yêu cầu. Bạn sẽ nhận email khi có kết quả.")).toBeVisible()
      await expect(offered.getByRole("button", { name: "Đang xử lý" })).toBeVisible()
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
  // Hold /api/perks until the skeleton state is captured, then release it and wait for the in-flight handler before
  // unrouting so Playwright's unroute cannot race route.continue().
  let releasePerks: () => void = () => {}
  const holdPerks = new Promise<void>((resolve) => {
    releasePerks = resolve
  })
  const perksRequest = page.waitForRequest(perksApi)
  await page.route(perksApi, async (route) => {
    await holdPerks
    await route.continue()
  })
  try {
    await Promise.all([perksRequest, page.goto("/perks")])
    await expect(page.getByTestId("perk-card")).toHaveCount(0)
    await shot(page, info, "perks-loading")
  } finally {
    releasePerks()
  }
  await page.unrouteAll({ behavior: "wait" })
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

test("an admin whose logo the server refuses fixes it and saves the same perk, not a second one", async ({
  page,
}, info) => {
  const perkName = `Gói dữ liệu thử ${info.project.name === "phone" ? "P" : "D"}${Date.now() % 100000}`
  const adminEmail = `e2e.perk.retry.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await page.goto("/admin/perks")
  await finishAdminSignIn(page, await enterCode(page, adminEmail))

  await page.getByRole("button", { name: "Thêm perk" }).click()
  await page.getByLabel("Tên perk").fill(perkName)
  // Typed as PNG, so only the server's sniffing refuses it, after the perk is created.
  await page
    .getByLabel("Logo")
    .setInputFiles({ name: "logo.png", mimeType: "image/png", buffer: Buffer.from("not a png") })
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Logo phải là ảnh JPEG, PNG hoặc WebP, tối đa 1 MB.")).toBeVisible()

  await page.getByLabel("Logo").setInputFiles(logo)
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Đã lưu perk")).toBeVisible()

  const perks = await (await page.request.get("/api/admin/perks")).json()
  const saved = perks.items.filter((p: { name: string }) => p.name === perkName)
  expect(saved).toHaveLength(1)
  expect(saved[0].logoUrl).toBeTruthy()
})

test("a category named like the filter's own choices filters its perks", async ({ page }) => {
  const perk = (id: string, name: string, category: string) => ({
    id,
    name,
    category,
    description: "",
    offer: "",
    steps: [],
    featured: false,
    status: "active",
    sortOrder: 0,
    createdAt: "2026-12-16T00:00:00Z",
  })
  await page.route(perksApi, (route) =>
    route.fulfill({
      json: {
        items: [
          perk("00000000-0000-7000-8000-000000000001", "Perk nhóm all", "all"),
          perk("00000000-0000-7000-8000-000000000002", "Perk nhóm mine", "mine"),
          perk("00000000-0000-7000-8000-000000000003", "Perk công cụ", "Công cụ"),
        ],
        categories: ["all", "mine", "Công cụ"],
      },
    }),
  )
  await page.goto("/perks")
  await expect(page.getByTestId("perk-card")).toHaveCount(3)

  await page.getByRole("button", { name: "mine", exact: true }).click()
  await expect(page.getByTestId("perk-card")).toHaveCount(1)
  await expect(card(page, "Perk nhóm mine")).toBeVisible()

  await page.getByRole("button", { name: "all", exact: true }).click()
  await expect(page.getByTestId("perk-card")).toHaveCount(1)
  await expect(card(page, "Perk nhóm all")).toBeVisible()
  await expect(page.getByRole("button", { name: "Tất cả", exact: true })).toHaveAttribute("aria-pressed", "false")

  await page.getByRole("button", { name: "Tất cả", exact: true }).click()
  await expect(page.getByTestId("perk-card")).toHaveCount(3)
})

test("a coming soon perk shows its badge and disabled button after active perks, and is managed in admin", async ({
  page,
}, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const perkName = `Gói GPU sắp mở ${tok}`
  const adminEmail = `e2e.perk.soon.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)

  await page.goto("/admin/perks")
  await expect(page.getByRole("main").getByRole("heading", { name: "Perk", exact: true })).toBeVisible()

  await page.getByRole("button", { name: "Thêm perk" }).click()
  await page.getByLabel("Tên perk").fill(perkName)
  await page.getByLabel("Ưu đãi").fill("Miễn phí 100 giờ GPU")
  await page.getByLabel("Nhóm").fill("Cloud & AI")
  await page.getByLabel("Mô tả ngắn").fill("Cụm GPU thử nghiệm cho mô hình nội bộ.")
  await page.getByLabel("Cách nhận").fill("Mở đăng ký trong đợt tới")
  await page.getByLabel("Thứ tự").fill("-100")
  await page.getByRole("combobox", { name: "Trạng thái" }).click()
  await page.getByRole("option", { name: "Sắp có" }).click()
  await expect(page.getByRole("checkbox", { name: "Nổi bật" })).toBeDisabled()
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Đã lưu perk")).toBeVisible()

  const row = page.getByRole("row").filter({ hasText: perkName })
  await expect(row.getByText("Sắp có")).toBeVisible()
  await shot(page, info, "admin-perks-coming-soon")

  const perks = await (await page.request.get("/api/perks")).json()
  const perk = perks.items.find((p: { name: string }) => p.name === perkName)
  expect(perk).toBeTruthy()
  expect(perk.status).toBe("coming_soon")
  expect(perk.featured).toBe(false)

  await page.goto("/perks")
  const soonCard = card(page, perkName)
  await expect(soonCard).toBeVisible()
  await expect(soonCard.getByText("Sắp có", { exact: true })).toBeVisible()
  await expect(soonCard.getByRole("button", { name: "Sắp mở" })).toBeDisabled()
  await expect(soonCard.getByRole("button", { name: "Xin perk" })).toHaveCount(0)

  // Ordered after active perks even with a lower sortOrder (-100).
  const names = await page.getByTestId("perk-card").locator("h2").allTextContents()
  expect(names.indexOf(perkName)).toBeGreaterThan(names.indexOf("Giờ tư vấn kỹ thuật"))
  await shot(page, info, "perks-coming-soon-list")

  await page.goto(`/perks?perk=${perk.id}`)
  const dialog = page.getByRole("dialog")
  await expect(dialog.getByRole("heading", { name: perkName })).toBeVisible()
  await expect(dialog.getByText("Sắp có", { exact: true })).toBeVisible()
  await expect(dialog.getByRole("button", { name: "Sắp mở" })).toBeDisabled()
  await expect(dialog.getByRole("button", { name: "Xin perk" })).toHaveCount(0)
  await shot(page, info, "perks-coming-soon-detail")
})

test("a coming soon perk with preregister allows pre-registration and filters in admin", async ({
  page,
  browser,
}, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const perkName = `Gói API sắp mở ${tok}`
  const adminEmail = `e2e.perk.prereg.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)

  await page.goto("/admin/perks")
  await expect(page.getByRole("main").getByRole("heading", { name: "Perk", exact: true })).toBeVisible()

  await page.getByRole("button", { name: "Thêm perk" }).click()
  await page.getByLabel("Tên perk").fill(perkName)
  await page.getByLabel("Ưu đãi").fill("Miễn phí 5 triệu token")
  await page.getByLabel("Nhóm").fill("Cloud & AI")
  await page.getByLabel("Mô tả ngắn").fill("Hạn mức thử nghiệm cho nhóm xây dựng trợ lý nội bộ.")
  await page.getByLabel("Cách nhận").fill("Đăng ký trước\nNhận mã khi mở đợt")
  await page.getByRole("combobox", { name: "Trạng thái" }).click()
  await page.getByRole("option", { name: "Sắp có" }).click()
  await expect(page.getByRole("switch", { name: "Cho đăng ký trước" })).toBeVisible()
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Đã lưu perk")).toBeVisible()

  const row = page.getByRole("row").filter({ hasText: perkName })
  const toggle = row.getByRole("switch", { name: /Cho đăng ký trước/ })
  await expect(toggle).toBeVisible()
  await expect(toggle).not.toBeChecked()
  await toggle.click()
  await expect(toggle).toBeChecked()
  await shot(page, info, "admin-perks-preregister-switch")

  // Guest sees "Đăng ký trước" enabled and is sent to sign-in on click.
  const guestCtx = await browser.newContext({ baseURL: info.project.use.baseURL, viewport: info.project.use.viewport })
  const guestPage = await guestCtx.newPage()
  await guestPage.goto("/perks")
  const preCard = card(guestPage, perkName)
  await expect(preCard).toBeVisible()
  await expect(preCard.getByText("Sắp có", { exact: true })).toBeVisible()
  await expect(preCard.getByRole("button", { name: "Đăng ký trước" })).toBeEnabled()
  await expect(preCard.getByRole("button", { name: "Sắp mở" })).toHaveCount(0)
  await shot(guestPage, info, "perks-preregister-card")

  await preCard.getByRole("button", { name: "Đăng ký trước" }).click()
  await expect(guestPage).toHaveURL(/\/sign-in\?.*reason=perk/)

  // Signed-in member pre-registers through the same request dialog.
  const memberEmail = uniqueEmail(info, "perk.prereg")
  await signInByApi(guestCtx.request, memberEmail)
  await guestPage.goto("/perks")
  await card(guestPage, perkName).getByRole("button", { name: "Đăng ký trước" }).click()
  const dialog = guestPage.getByRole("dialog")
  await expect(dialog.getByRole("heading", { name: perkName })).toBeVisible()
  await expect(dialog.getByLabel("Dùng cho ý tưởng nào")).toBeVisible()
  await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Đăng ký trước để chạy thử nghiệm ngay khi mở đợt.")
  await shot(guestPage, info, "perks-preregister-dialog")
  await dialog.getByRole("button", { name: "Đăng ký trước" }).click()

  await expect(dialog).toBeHidden()
  await expect(card(guestPage, perkName).getByRole("button", { name: "Đã đăng ký trước" })).toBeVisible()
  await shot(guestPage, info, "perks-preregister-done")
  await guestCtx.close()

  // Admin sees the "Đăng ký trước" badge and filters by kind.
  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await page.getByRole("link", { name: "Yêu cầu perk", exact: true }).click()
  await expect(page.getByRole("main").getByRole("heading", { name: "Yêu cầu perk" })).toBeVisible()
  await page.getByRole("combobox", { name: "Lọc theo loại" }).click()
  await page.getByRole("option", { name: "Đăng ký trước" }).click()
  await expect(page).toHaveURL(/kind=preregister/)
  const reqRow = page.getByRole("row").filter({ hasText: memberEmail })
  await expect(reqRow).toBeVisible()
  await expect(reqRow.getByText("Đăng ký trước", { exact: true })).toBeVisible()
  await shot(page, info, "admin-perk-requests-preregister")
})
