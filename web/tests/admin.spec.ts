import { expect, test, type Locator, type Page, type TestInfo } from "@playwright/test"
import { join } from "node:path"

import { grantAdmin } from "./fasttrack.ts"
import { enterCode, shot, signInByApi, uniqueEmail } from "./support.ts"

const cover = join(import.meta.dirname, "fixtures", "cover.jpg")

// An admin made on the command line signs in through the page, with a fresh email per call to stay under the per-email code limit.
async function signInAdmin(page: Page, info: TestInfo, who = "content") {
  const email = `e2e.${who}.admin.${info.project.name}.${info.repeatEachIndex}.${Date.now().toString(36)}@example.com`
  grantAdmin(email)
  await page.goto("/admin")
  const code = await enterCode(page, email)
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(code)
  await expect(
    page.getByText("Giới thiệu bạn một chút").or(page.getByRole("heading", { name: "Ý tưởng" })),
  ).toBeVisible()
  if (await page.getByText("Giới thiệu bạn một chút").isVisible()) {
    await page.getByLabel("Tên hiển thị").fill("Quản trị viên")
    await page.getByRole("button", { name: "Bắt đầu" }).click()
  }
  await expect(page).toHaveURL(/\/admin\/ideas$/)
}

// Other tests report too, so a card may sit on any page of the list; "Tải thêm" leaves with the last page.
async function loadReportsUntilVisible(page: Page, card: Locator) {
  const more = page.getByRole("button", { name: "Tải thêm" })
  await expect(async () => {
    // Wait for the current page to render before checking visibility so we don't click "Tải thêm" while loading.
    await expect(card.or(more).first()).toBeVisible({ timeout: 2000 })
    if (!(await card.isVisible())) {
      // On phone the bottom toast sits over "Tải thêm", and retrying click() hovers it and pauses its auto-dismiss.
      await expect(page.locator("[data-sonner-toast]")).toHaveCount(0, { timeout: 6000 })
      await more.click({ timeout: 2000 })
    }
    await expect(card).toBeVisible({ timeout: 2000 })
  }).toPass({ timeout: 60_000 })
}

async function openAdminPage(page: Page, info: TestInfo, name: string) {
  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await page.getByRole("link", { name, exact: true }).click()
  await expect(page.getByRole("main").getByRole("heading", { name, exact: true })).toBeVisible()
}

test("an admin runs challenges, statuses, reports, author looks and the site's words", async ({
  page,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now() % 100000}`
  const challengeTitle = `Giảm thời gian chờ ở quầy ${tok}`

  await signInAdmin(page, info)

  // A challenge with a cover, made in the form.
  await openAdminPage(page, info, "Đề bài")
  await page.getByRole("button", { name: "Thêm đề bài" }).click()
  await page.getByLabel("Tên đề bài").fill(challengeTitle)
  await page.getByLabel("Mô tả").fill("Khách đang chờ trung bình 12 phút ở quầy. Ta cần cách để giảm còn dưới 5 phút.")
  await page.getByLabel("Người đặt đề").fill("Nhóm Vận hành")
  await page.getByLabel("Được hỗ trợ").fill("Dữ liệu lượt chờ 3 tháng, 10 giờ tư vấn, ngân sách làm thử")
  const deadline = new Date(Date.now() + 20 * 24 * 3600 * 1000).toLocaleDateString("en-CA")
  await page.getByLabel("Hạn").fill(deadline)
  await page.getByLabel("Ảnh bìa").setInputFiles(cover)
  await expect(page.getByRole("dialog").locator("img")).toBeVisible()
  await shot(page, info, "admin-challenge-form")
  await page.getByRole("button", { name: "Lưu đề bài" }).click()
  await expect(page.getByText("Đã lưu đề bài")).toBeVisible()
  await expect(page.getByRole("link", { name: challengeTitle })).toBeVisible()
  await shot(page, info, "admin-challenges")

  const list = await (await page.request.get("/api/challenges")).json()
  const challenge = list.items.find((c: { title: string }) => c.title === challengeTitle)
  expect(challenge.coverUrl).toBeTruthy()

  // A member posts an anonymous idea for it, and a guest reports a comment on it.
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  const memberEmail = uniqueEmail(info, "anonymous.author")
  await signInByApi(member, memberEmail)
  const ideaTitle = `Đặt lịch đến quầy qua ứng dụng ${tok}`
  const ideaRes = await member.post("/api/ideas", {
    data: {
      title: ideaTitle,
      description: "Khách chọn giờ đến, quầy biết trước lượng khách theo từng khung giờ.",
      anonymous: true,
      challengeId: challenge.id,
    },
  })
  expect(ideaRes.status(), await ideaRes.text()).toBe(201)
  const idea = await ideaRes.json()

  const guest = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  const commentText = `Bình luận cần ẩn ${tok}`
  const commentRes = await guest.post(`/api/ideas/${idea.id}/comments`, { data: { body: commentText } })
  expect(commentRes.status(), await commentRes.text()).toBe(201)
  const comment = await commentRes.json()
  expect((await guest.post(`/api/comments/${comment.id}/reports`, { data: { reason: "abuse" } })).status()).toBe(204)
  expect((await guest.post(`/api/ideas/${idea.id}/reports`, { data: { reason: "spam" } })).status()).toBe(204)

  // The public pages show it.
  await page.goto("/challenges")
  const card = page.getByRole("link", { name: new RegExp(challengeTitle) })
  await expect(card).toBeVisible()
  await expect(card.getByText(/^Còn 2[01] ngày$/)).toBeVisible()
  await expect(card.getByText("1 ý tưởng")).toBeVisible()
  await shot(page, info, "challenges")
  await card.click()
  await expect(page.getByRole("heading", { level: 1, name: challengeTitle })).toBeVisible()
  await expect(page.getByRole("complementary").getByText("Nhóm Vận hành")).toBeVisible()
  await expect(page.getByRole("link", { name: new RegExp(ideaTitle) })).toBeVisible()
  await shot(page, info, "challenge")
  await page.getByRole("link", { name: "Đăng ý tưởng cho đề này" }).click()
  await expect(page).toHaveURL(`/?challenge=${challenge.slug}#composer`)
  await expect(page.getByTestId("composer").getByRole("combobox", { name: "Thuộc đề bài nào" })).toHaveValue(
    challengeTitle,
  )

  // The idea's status, then a look at its anonymous author, which the audit trail lists with its reason.
  await page.goto("/admin/ideas")
  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill(tok)
  const row = page.getByRole("row", { name: new RegExp(ideaTitle) })
  await expect(row).toBeVisible()
  await row.getByRole("combobox", { name: `Trạng thái của "${ideaTitle}"` }).click()
  await page.getByRole("option", { name: "Đang làm" }).click()
  await expect(page.getByText('Đã chuyển sang "Đang làm"')).toBeVisible()
  await shot(page, info, "admin-ideas")

  await row.getByRole("button", { name: "Xem người đăng" }).click()
  const dialog = page.getByRole("alertdialog")
  await dialog.getByRole("button", { name: "Xem người đăng" }).click()
  await expect(dialog.getByText("Bạn ghi lý do trước khi xem.")).toBeVisible()
  await dialog.getByLabel("Lý do xem?").fill("Bài bị báo cáo spam, cần liên hệ người đăng")
  await shot(page, info, "admin-reveal-reason")
  await dialog.getByRole("button", { name: "Xem người đăng" }).click()
  await expect(dialog.getByText(memberEmail)).toBeVisible()
  await shot(page, info, "admin-reveal-shown")
  await dialog.getByRole("button", { name: "Đóng" }).click()

  // The reported comment is hidden; the idea's report is dismissed.
  await page.goto("/admin/reports")
  const commentCard = page.getByRole("listitem").filter({ hasText: commentText })
  await loadReportsUntilVisible(page, commentCard)
  await shot(page, info, "admin-reports")
  await commentCard.getByRole("button", { name: "Ẩn" }).click()
  const commentRefetch = page.waitForResponse(
    (r) => r.url().includes("/api/admin/reports") && r.request().method() === "GET" && r.ok(),
  )
  await page.getByRole("alertdialog").getByRole("button", { name: "Ẩn" }).click()
  await expect(page.getByText("Đã ẩn bình luận")).toBeVisible()
  await commentRefetch
  await loadReportsUntilVisible(page, commentCard)
  await expect(commentCard.getByText("Đã ẩn")).toBeVisible()
  const ideaCard = page.getByRole("listitem").filter({ hasText: ideaTitle }).filter({ hasText: "Spam" })
  await loadReportsUntilVisible(page, ideaCard)
  await ideaCard.getByRole("button", { name: "Bỏ qua" }).click()
  await page.getByRole("alertdialog").getByRole("button", { name: "Bỏ qua" }).click()
  await expect(page.getByText("Đã bỏ qua báo cáo")).toBeVisible()
  await expect(ideaCard).toHaveCount(0)
  const hidden = await guest.get(`/api/ideas/${idea.id}/comments`)
  expect((await hidden.json()).items.map((c: { id: string }) => c.id)).not.toContain(comment.id)

  await page.goto("/admin/audit")
  const look = page.getByRole("row", { name: new RegExp(`Xem người đăng.*${ideaTitle}`) })
  await expect(look.getByText("Lý do: Bài bị báo cáo spam, cần liên hệ người đăng")).toBeVisible()
  await expect(page.getByRole("row", { name: new RegExp(`Bỏ qua báo cáo.*${ideaTitle}`) })).toBeVisible()
  await shot(page, info, "admin-audit")

  // The site's words load on both projects; writes live in the serial desktop-only group below so they cannot race.
  await page.goto("/admin/settings")
  await expect(page.getByLabel("Tên sản phẩm")).toHaveValue(/.+/)
  await shot(page, info, "admin-settings")

  await member.dispose()
  await guest.dispose()
})

test("the ideas table keeps to its pages and the audit trail shows what was just done", async ({
  page,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now() % 100000}`
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  await signInByApi(member, uniqueEmail(info, "many.ideas"))
  const ids: string[] = []
  for (let i = 0; i < 27; i++) {
    const res = await member.post("/api/ideas", {
      data: { title: `Ý tưởng số ${i} ${tok}`, description: "Một ý tưởng để lật trang bảng quản trị." },
    })
    expect(res.status(), await res.text()).toBe(201)
    ids.push((await res.json()).id)
  }
  await member.dispose()

  await signInAdmin(page, info, "table")
  const done = await page.request.put(`/api/admin/ideas/${ids[0]}/status`, { data: { status: "done" } })
  expect(done.status(), await done.text()).toBe(200)

  // A filter already fetched once, picked from page 2, shows its rows from its first page.
  await openAdminPage(page, info, "Nhật ký")
  await openAdminPage(page, info, "Ý tưởng")
  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill(tok)
  const statusFilter = page.getByRole("combobox", { name: "Lọc theo trạng thái" })
  await statusFilter.click()
  await page.getByRole("option", { name: "Đã xong" }).click()
  await expect(page.getByRole("row", { name: new RegExp(`Ý tưởng số 0 ${tok}`) })).toBeVisible()
  await statusFilter.click()
  await page.getByRole("option", { name: "Mọi trạng thái" }).click()
  await expect(page.getByText("Trang 1 / 2")).toBeVisible()
  await page.getByRole("button", { name: "Trang sau" }).click()
  await expect(page.getByText("Trang 2 / 2")).toBeVisible()
  await statusFilter.click()
  await page.getByRole("option", { name: "Đã xong" }).click()
  await expect(page.getByRole("row", { name: new RegExp(`Ý tưởng số 0 ${tok}`) })).toBeVisible()
  await expect(page.getByText("Trang 1 / 1")).toBeVisible()

  // Hiding it is in the audit trail opened again from the menu, within the queries' stale time.
  await page
    .getByRole("row", { name: new RegExp(`Ý tưởng số 0 ${tok}`) })
    .getByRole("button", { name: "Ẩn" })
    .click()
  await expect(page.getByText("Đã ẩn ý tưởng")).toBeVisible()
  await openAdminPage(page, info, "Nhật ký")
  await expect(page.getByRole("row", { name: new RegExp(`Ẩn nội dung.*Ý tưởng số 0 ${tok}`) })).toBeVisible()
})

test("a member is refused the admin pages", async ({ page }, info) => {
  await signInByApi(page.request, uniqueEmail(info, "not.admin"))
  await page.goto("/admin/ideas")
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole("link", { name: "Ý tưởng", exact: true }).first()).toBeVisible()
})

test("a challenge saved before its cover fails stays saved, and the retry changes it", async ({ page }, info) => {
  const title = `Đề bài có ảnh bìa lỗi ${info.project.name} ${Date.now() % 100000}`
  await signInAdmin(page, info, "challenge.cover")
  await openAdminPage(page, info, "Đề bài")
  await page.getByRole("button", { name: "Thêm đề bài" }).click()
  await page.getByLabel("Tên đề bài").fill(title)
  await page.getByLabel("Ảnh bìa").setInputFiles(cover)

  await page.route("**/api/admin/challenges/*/cover", (route) => route.abort())
  await page.getByRole("button", { name: "Lưu đề bài" }).click()
  const sheet = page.getByRole("dialog")
  await expect(sheet.getByText("Đã lưu đề bài nhưng chưa tải được ảnh bìa.")).toBeVisible()
  await expect(sheet.getByRole("heading", { name: "Sửa đề bài" })).toBeVisible()
  await shot(page, info, "admin-challenge-cover-failed")

  await page.unroute("**/api/admin/challenges/*/cover")
  await page.getByRole("button", { name: "Lưu đề bài" }).click()
  await expect(page.getByText("Đã lưu đề bài", { exact: true })).toBeVisible()
  await expect(sheet).toHaveCount(0)
  const list = await (await page.request.get("/api/challenges")).json()
  const made = list.items.filter((c: { title: string }) => c.title === title)
  expect(made).toHaveLength(1)
  expect(made[0].coverUrl).toBeTruthy()
})

test("the challenge lists show an error, not the empty state, when they cannot load", async ({ page }, info) => {
  await signInAdmin(page, info, "challenge.error")
  await page.route("**/api/challenges", (route) => route.abort())

  await page.goto("/challenges")
  await expect(page.getByText("Chưa tải được đề bài.")).toBeVisible()
  await expect(page.getByText("Chưa có đề bài nào")).toHaveCount(0)
  await shot(page, info, "challenges-error")

  await page.goto("/admin/challenges")
  await expect(page.getByText("Chưa tải được đề bài.")).toBeVisible()
  await expect(page.getByText("Chưa có đề bài nào")).toHaveCount(0)
  await shot(page, info, "admin-challenges-error")

  await page.unroute("**/api/challenges")
  await page.getByRole("button", { name: "Thử lại" }).click()
  await expect(page.getByText("Chưa tải được đề bài.")).toHaveCount(0)
})

test("the reports page loads past its first 100 reports and words each decision for its target", async ({
  page,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  await signInByApi(member, uniqueEmail(info, "many.reports"))
  const ideaRes = await member.post("/api/ideas", {
    data: { title: `Ý tưởng bị báo cáo nhiều ${tok}`, description: "Một ý tưởng để lật trang báo cáo." },
  })
  expect(ideaRes.status(), await ideaRes.text()).toBe(201)
  const idea = await ideaRes.json()
  const commentRes = await member.post(`/api/ideas/${idea.id}/comments`, {
    data: { body: `Bình luận bị báo cáo ${tok}` },
  })
  expect(commentRes.status(), await commentRes.text()).toBe(201)
  const comment = await commentRes.json()
  await member.dispose()

  // 101 browsers report the idea, the first one with its own note, which the first page of 100 leaves out.
  const report = async (target: string, note: string) => {
    const guest = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
    const res = await guest.post(target, { data: { reason: "spam", note } })
    expect(res.status(), await res.text()).toBe(204)
    await guest.dispose()
  }
  await report(`/api/ideas/${idea.id}/reports`, `Báo cáo đầu tiên ${tok}`)
  for (let batch = 0; batch < 4; batch++)
    await Promise.all(
      Array.from({ length: 25 }, (_, i) => report(`/api/ideas/${idea.id}/reports`, `Báo cáo ${batch * 25 + i} ${tok}`)),
    )
  await report(`/api/comments/${comment.id}/reports`, "")

  await signInAdmin(page, info, "reports")
  await openAdminPage(page, info, "Báo cáo")
  const ideaCard = page.getByRole("listitem").filter({ hasText: `Ý tưởng bị báo cáo nhiều ${tok}` })
  await loadReportsUntilVisible(page, ideaCard.getByText("101 báo cáo"))
  await expect(ideaCard.getByText(`Báo cáo đầu tiên ${tok}`)).toHaveCount(0)
  await loadReportsUntilVisible(page, ideaCard.getByText(`Báo cáo đầu tiên ${tok}`))

  const commentCard = page.getByRole("listitem").filter({ hasText: `Bình luận bị báo cáo ${tok}` })
  await commentCard.getByRole("button", { name: "Ẩn" }).click()
  await expect(page.getByRole("alertdialog").getByText("Mọi người sẽ không thấy bình luận này nữa.")).toBeVisible()
  await shot(page, info, "admin-reports-hide-comment")
  await page.getByRole("alertdialog").getByRole("button", { name: "Huỷ" }).click()

  await ideaCard.getByRole("button", { name: "Ẩn" }).click()
  await expect(
    page
      .getByRole("alertdialog")
      .getByText("Mọi người sẽ không thấy ý tưởng này nữa. Bạn có thể hiện lại ở trang Ý tưởng."),
  ).toBeVisible()
  const ideaRefetch = page.waitForResponse(
    (r) => r.url().includes("/api/admin/reports") && r.request().method() === "GET" && r.ok(),
  )
  await page.getByRole("alertdialog").getByRole("button", { name: "Ẩn" }).click()
  await expect(page.getByText("Đã ẩn ý tưởng")).toBeVisible()
  await ideaRefetch
  await loadReportsUntilVisible(page, ideaCard)
  await expect(ideaCard.getByText("Đã ẩn")).toBeVisible()
  await ideaCard.getByRole("button", { name: "Bỏ qua" }).click()
  await expect(
    page.getByRole("alertdialog").getByText("Nội dung vẫn ẩn như cũ và báo cáo rời khỏi danh sách."),
  ).toBeVisible()
  await shot(page, info, "admin-reports-dismiss-hidden")
})

test("hiding a report does not lose its refetch if load more is clicked while refreshing", async ({
  page,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  await signInByApi(member, uniqueEmail(info, "reports.refetch"))
  const fillerRes = await member.post("/api/ideas", {
    data: { title: `Ý tưởng nền báo cáo ${tok}`, description: "Ý tưởng tạo trang tiếp theo cho danh sách báo cáo." },
  })
  expect(fillerRes.status(), await fillerRes.text()).toBe(201)
  const filler = await fillerRes.json()
  const targetTitle = `Ý tưởng cần giữ trạng thái ẩn ${tok}`
  const targetRes = await member.post("/api/ideas", {
    data: { title: targetTitle, description: "Ý tưởng được ẩn khi đang có trang sau." },
  })
  expect(targetRes.status(), await targetRes.text()).toBe(201)
  const target = await targetRes.json()
  await member.dispose()

  const report = async (ideaId: string) => {
    const guest = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
    const res = await guest.post(`/api/ideas/${ideaId}/reports`, { data: { reason: "spam" } })
    expect(res.status(), await res.text()).toBe(204)
    await guest.dispose()
  }
  // 101 older reports guarantee a next page ("Tải thêm") after the page holding targetTitle.
  await report(filler.id)
  for (let batch = 0; batch < 4; batch++) await Promise.all(Array.from({ length: 25 }, () => report(filler.id)))
  await report(target.id)

  const adminEmail = uniqueEmail(info, "reports.refetch.admin")
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)
  await page.goto("/admin/reports")
  const targetCard = page.getByRole("listitem").filter({ hasText: targetTitle })
  await loadReportsUntilVisible(page, targetCard)
  const more = page.getByRole("button", { name: "Tải thêm" })
  await expect(more).toBeVisible()

  let held = false
  let markStarted!: () => void
  let releaseRefetch!: () => void
  const refetchStarted = new Promise<void>((resolve) => {
    markStarted = resolve
  })
  const holdRefetch = new Promise<void>((resolve) => {
    releaseRefetch = resolve
  })
  await page.route("**/api/admin/reports*", async (route) => {
    if (route.request().method() === "GET" && !held) {
      held = true
      markStarted()
      await holdRefetch
    }
    await route.continue().catch(() => undefined)
  })

  await targetCard.getByRole("button", { name: "Ẩn" }).click()
  await page.getByRole("alertdialog").getByRole("button", { name: "Ẩn" }).click()
  await expect(page.getByText("Đã ẩn ý tưởng")).toBeVisible()
  await refetchStarted

  if (await more.isEnabled()) await more.click()
  const refetchDone = page.waitForResponse(
    (r) => r.url().includes("/api/admin/reports") && r.request().method() === "GET" && r.ok(),
  )
  releaseRefetch()
  await page.unroute("**/api/admin/reports*")
  await refetchDone

  await loadReportsUntilVisible(page, targetCard)
  await expect(targetCard.getByText("Đã ẩn")).toBeVisible()
  await expect(more).toBeEnabled()
})

test("hiding an idea disables load more while the list refetches and shows the new state after", async ({
  page,
  playwright,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  await signInByApi(member, uniqueEmail(info, "ideas.refetch"))
  // 101 ideas matching tok guarantee multiple pages ("Tải thêm" visible, 50 per page) with the target newest on page 1.
  for (let batch = 0; batch < 4; batch++) {
    await Promise.all(
      Array.from({ length: 25 }, async (_, i) => {
        const res = await member.post("/api/ideas", {
          data: {
            title: `Ý tưởng nền bảng quản trị ${batch * 25 + i} ${tok}`,
            description: "Ý tưởng tạo trang tiếp theo cho bảng ý tưởng quản trị.",
          },
        })
        expect(res.status(), await res.text()).toBe(201)
      }),
    )
  }
  const targetTitle = `Ý tưởng cần giữ trạng thái ẩn ${tok}`
  const targetRes = await member.post("/api/ideas", {
    data: { title: targetTitle, description: "Ý tưởng được ẩn khi đang có trang sau." },
  })
  expect(targetRes.status(), await targetRes.text()).toBe(201)
  await member.dispose()

  const adminEmail = uniqueEmail(info, "ideas.refetch.admin")
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)
  await page.goto("/admin/ideas")
  const filtered = page.waitForResponse(
    (r) => r.url().includes("/api/admin/ideas") && r.url().includes(`q=${tok}`) && r.ok(),
  )
  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill(tok)
  await filtered
  const targetRow = page.getByRole("row", { name: new RegExp(targetTitle) })
  await expect(targetRow).toBeVisible()
  const more = page.getByRole("button", { name: "Tải thêm" })
  await expect(more).toBeVisible()
  await expect(more).toBeEnabled()

  let held = false
  let markStarted!: () => void
  let releaseRefetch!: () => void
  const refetchStarted = new Promise<void>((resolve) => {
    markStarted = resolve
  })
  const holdRefetch = new Promise<void>((resolve) => {
    releaseRefetch = resolve
  })
  await page.route("**/api/admin/ideas*", async (route) => {
    if (route.request().method() === "GET" && !held) {
      held = true
      markStarted()
      await holdRefetch
    }
    await route.continue().catch(() => undefined)
  })

  try {
    await targetRow.getByRole("button", { name: "Ẩn" }).click()
    await expect(page.getByText("Đã ẩn ý tưởng")).toBeVisible()
    await refetchStarted

    await expect(more).toBeDisabled()

    const refetchDone = page.waitForResponse(
      (r) => r.url().includes("/api/admin/ideas") && r.request().method() === "GET" && r.ok(),
    )
    releaseRefetch()
    await page.unroute("**/api/admin/ideas*")
    await refetchDone

    await expect(targetRow.getByText("Đang ẩn")).toBeVisible()
    await expect(targetRow.getByRole("button", { name: "Hiện lại" })).toBeVisible()
    await expect(more).toBeEnabled()
  } finally {
    releaseRefetch()
    await page.unroute("**/api/admin/ideas*").catch(() => undefined)
  }
})

test.describe("site settings", () => {
  // site_settings is a single global row shared across projects; keep every test that writes it serial in the desktop
  // project only (phone hides the top-bar product name anyway).
  test.describe.configure({ mode: "serial" })
  test.skip(({ isMobile }) => isMobile, "site_settings is a single global row shared across projects")

  test("the product name shows in the top bar and a change of the site's words reads in the audit trail", async ({
    page,
  }, info) => {
    const name = `Fast Track ${info.project.name} ${Date.now().toString(36)}-${info.repeatEachIndex}`
    await signInAdmin(page, info, "settings")
    await page.goto("/admin/settings")
    await expect(page.getByText("Hiện ở thanh trên cùng.")).toBeVisible()
    await page.getByLabel("Tên sản phẩm").fill(name)
    await page.getByRole("button", { name: "Lưu" }).click()
    await expect(page.getByText("Đã lưu cài đặt trang")).toBeVisible()

    try {
      await page.goto("/")
      await expect(page.getByRole("banner").getByText(name)).toBeVisible()
      await page.goto("/admin/audit")
      await expect(
        page
          .getByRole("row", { name: /Đổi cài đặt trang/ })
          .first()
          .getByText("Tên sản phẩm"),
      ).toBeVisible()
      await shot(page, info, "admin-audit-settings")
    } finally {
      // Restore the migration's default so later tests and runs see the original product name.
      const back = await page.request.get("/api/site-settings")
      const settings = await back.json()
      const res = await page.request.put("/api/admin/site-settings", {
        data: {
          productName: "Technology Fast Track",
          heroEyebrow: settings.heroEyebrow,
          heroTitle: settings.heroTitle,
          heroSubtitle: settings.heroSubtitle,
        },
      })
      expect(res.status(), await res.text()).toBe(200)
    }
  })
})
