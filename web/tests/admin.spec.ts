import { expect, test, type Page, type TestInfo } from "@playwright/test"
import { join } from "node:path"

import { grantAdmin } from "./fasttrack.ts"
import { enterCode, shot, signInByApi, uniqueEmail } from "./support.ts"

const cover = join(import.meta.dirname, "fixtures", "cover.jpg")

// An admin made on the command line signs in through the page, once per run of a project.
async function signInAdmin(page: Page, info: TestInfo, who = "content") {
  const email = `e2e.${who}.admin.${info.project.name}@example.com`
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
  await expect(commentCard).toBeVisible()
  await shot(page, info, "admin-reports")
  await commentCard.getByRole("button", { name: "Ẩn" }).click()
  await page.getByRole("alertdialog").getByRole("button", { name: "Ẩn" }).click()
  await expect(page.getByText("Đã ẩn bình luận")).toBeVisible()
  await expect(commentCard.getByText("Đã ẩn")).toBeVisible()
  const ideaCard = page.getByRole("listitem").filter({ hasText: ideaTitle }).filter({ hasText: "Spam" })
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

  // The site's words, saved as they are.
  await page.goto("/admin/settings")
  await expect(page.getByLabel("Tên sản phẩm")).toHaveValue(/.+/)
  await shot(page, info, "admin-settings")
  await page.getByRole("button", { name: "Lưu" }).click()
  await expect(page.getByText("Đã lưu cài đặt trang")).toBeVisible()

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
