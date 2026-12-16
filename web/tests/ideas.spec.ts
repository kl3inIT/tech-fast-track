import { copyFileSync, mkdirSync } from "node:fs"

import { expect, test, type Locator, type Page, type TestInfo } from "@playwright/test"

import { issueCode, port } from "./fasttrack.ts"
import { enterCode, signInByApi } from "./support.ts"

// The feed, the composer and the idea page against the sample data `fasttrack seed -sample` adds (tests/serve.ts).

// A composer shot is of the screen around it: a full-page shot draws the sticky bar where the page was scrolled to.
async function shot(page: Page, info: TestInfo, name: string, fullPage = true) {
  if (!fullPage)
    await page.getByTestId("composer").evaluate((el) => {
      const view = el.ownerDocument.defaultView!
      view.scrollTo({ top: el.getBoundingClientRect().top + view.scrollY - 140 })
    })
  await page.screenshot({
    path: `test-results/screens/${info.project.name}-${name}.png`,
    fullPage,
    animations: "disabled",
  })
}

// Viewport-sized screenshot (1440x900 desktop, 390x844 phone) for PR evidence.
async function viewportShot(page: Page, info: TestInfo, name: string, clipY?: number) {
  const viewport = page.viewportSize()!
  await page.screenshot({
    path: `test-results/screens/${info.project.name}-${name}.png`,
    fullPage: clipY !== undefined,
    ...(clipY !== undefined
      ? { clip: { x: 0, y: Math.max(0, Math.round(clipY)), width: viewport.width, height: viewport.height } }
      : {}),
    animations: "disabled",
  })
}

// A frame of a short recording of one element, for the pull request's GIFs.
async function frame(target: Locator, info: TestInfo, name: string, n: number) {
  await target.screenshot({
    path: `test-results/frames/${info.project.name}-${name}-${String(n).padStart(2, "0")}.png`,
  })
}

function unique(info: TestInfo, words: string) {
  return `${words} ${info.project.name} ${Date.now().toString(36)}`
}

const feedApi = /\/api\/ideas(\?|$)/

async function openComposer(page: Page) {
  await page.getByPlaceholder("Bạn có ý tưởng gì?").click()
  await expect(page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" })).toBeFocused()
}

// Upvote and wait for PUT /vote before any reload or navigation: the button updates optimistically, so reloading right
// after the optimistic count can abort the in-flight request.
async function upvoteAndConfirm(page: Page, vote: Locator, expectedCount: string) {
  const response = page.waitForResponse(
    (res) => res.request().method() === "PUT" && /\/api\/ideas\/[^/]+\/vote$/.test(res.url()),
  )
  await vote.click()
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await expect(vote.getByTestId("vote-count")).toHaveText(expectedCount)
  expect((await response).status()).toBe(200)
  await expect(vote).not.toHaveAttribute("aria-busy", "true")
}

async function signIn(page: Page, info: TestInfo, name: string) {
  const email = `${name.split(" ").pop()!.toLowerCase()}.${info.project.name}.${Date.now()}@example.com`
  await page.goto("/")
  await page.getByRole("button", { name: "Đăng nhập" }).click()
  await page.getByLabel("Email của bạn").fill(email)
  await page.getByRole("button", { name: "Gửi mã" }).click()
  await expect(page.getByText(`Nhập mã 6 số quản trị viên đưa cho ${email}`)).toBeVisible()
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(issueCode(email))
  await expect(page.getByText("Giới thiệu bạn một chút")).toBeVisible()
  await page.getByLabel("Tên hiển thị").fill(name)
  await page.getByLabel("Nhóm / phòng ban").fill("Nhóm Sản phẩm")
  await page.getByRole("button", { name: "Bắt đầu" }).click()
  await expect(page).toHaveURL(/\/$/)
}

test("the feed shows the sample ideas, sorts, searches and filters", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByRole("heading", { name: "Có ý tưởng công nghệ? Đưa nó đi nhanh hơn." })).toBeVisible()
  const feed = page.getByTestId("feed")
  await expect(feed.getByTestId("idea-card").first()).toBeVisible()
  await expect(page.getByTestId("headline-numbers")).toContainText("lượt upvote")
  await expect(page.getByTestId("challenge-card").first()).toBeVisible()
  await page.waitForTimeout(1500)
  await shot(page, info, "feed")

  await page.getByRole("button", { name: "Nhiều upvote" }).click()
  await expect(page).toHaveURL(/sort=top/)
  // The sample idea with the most upvotes comes first.
  await expect(feed.getByTestId("idea-card").first()).toContainText("Hỏi đáp quy trình bằng tiếng Việt")

  await page.getByRole("button", { name: "Mới nhất" }).click()
  await expect(page).toHaveURL(/sort=new/)

  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill("biểu mẫu")
  await expect(page).toHaveURL(/q=/)
  await expect(feed.getByTestId("idea-card").first()).toContainText("Một biểu mẫu cho người mới")

  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill("không có ý tưởng nào như thế này")
  await expect(page.getByText("Không có ý tưởng nào khớp “không có ý tưởng nào như thế này”.")).toBeVisible()
  await shot(page, info, "feed-empty-search")
  await page.getByRole("button", { name: "Xoá tìm kiếm" }).click()
  await expect(feed.getByTestId("idea-card").first()).toBeVisible()

  if (info.project.name === "phone") {
    await page.getByRole("button", { name: "Lọc ý tưởng" }).click()
    await expect(page.getByRole("dialog", { name: "Lọc ý tưởng" })).toBeVisible()
    await shot(page, info, "feed-filter-sheet")
  }
  await page.getByRole("button", { name: "Đã lên kế hoạch" }).click()
  await expect(page).toHaveURL(/status=planned/)
  await expect(feed.getByTestId("idea-card")).toHaveCount(1)
  await expect(feed.getByTestId("idea-card")).toContainText("Hỏi đáp quy trình bằng tiếng Việt")

  if (info.project.name === "phone") await page.getByRole("button", { name: "Lọc ý tưởng" }).click()
  await page.getByRole("button", { name: "Đề tự do" }).click()
  await expect(page).toHaveURL(/challenge=free/)
  await expect(page.getByText("Không tìm thấy ý tưởng nào khớp.")).toBeVisible()
})

test("the feed shows skeleton cards while it loads, and its empty state", async ({ page }, info) => {
  await page.route(feedApi, async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 4000))
    await route.continue()
  })
  await page.goto("/")
  await expect(page.getByTestId("idea-card-skeleton").first()).toBeVisible()
  await shot(page, info, "feed-loading")

  await page.unroute(feedApi)
  // A new deployment starts with no ideas at all.
  await page.route(feedApi, (route) => route.fulfill({ json: { items: [] } }))
  await page.goto("/")
  await expect(page.getByText("Chưa có ý tưởng nào. Bạn đăng ý tưởng đầu tiên nhé.")).toBeVisible()
  await shot(page, info, "feed-empty")
  await page.getByTestId("feed-empty").getByRole("button", { name: "Đăng ý tưởng" }).click()
  await expect(page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" })).toBeFocused()
})

// Recorded, so the pull request can show the composer and a vote moving.
test.use({ video: "on" })

test("a guest posts an idea, votes, comments, replies and reports", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByTestId("feed").getByTestId("idea-card").first()).toBeVisible()
  const composer = page.getByTestId("composer")
  await frame(composer, info, "composer", 0)
  await openComposer(page)
  await expect(composer.getByText(/Bạn đang là .+/)).toBeVisible()
  await expect(composer.getByText("Bài sẽ hiện dưới tên này.")).toBeVisible()
  await expect(composer.getByRole("combobox", { name: "Thuộc đề bài nào" })).toHaveValue("Đề tự do")

  // The guest's nickname can be rerolled.
  const nicknameLine = composer.getByText(/Bạn đang là .+/)
  const before = await nicknameLine.textContent()
  await composer.getByRole("button", { name: "Đổi tên khác" }).click()
  await expect(nicknameLine).not.toHaveText(before!)

  // Similar ideas show from five characters on.
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).pressSequentially("Bảng theo dõi thiết bị", {
    delay: 30,
  })
  await expect(composer.getByTestId("similar-ideas")).toContainText("Bảng theo dõi thiết bị cho mượn")
  await page.waitForTimeout(300)
  await frame(composer, info, "composer", 1)
  await shot(page, info, "composer-similar", false)

  const title = unique(info, "Sổ tay thiết bị cho nhóm kỹ thuật")
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).fill(title)
  await composer.getByRole("textbox", { name: "Mô tả ý tưởng" }).fill("Ai cần thiết bị thì gọi 0912 345 678.")
  await composer.getByRole("textbox", { name: "Cần gì để làm" }).fill("Danh sách thiết bị hiện có")
  await composer.getByRole("textbox", { name: "Cần gì để làm" }).press("Enter")
  await composer.getByRole("combobox", { name: "Loại" }).click()
  await page.getByRole("option", { name: "Người", exact: true }).click()
  await composer.getByRole("textbox", { name: "Cần gì để làm" }).fill("Một bạn làm giao diện")
  await composer.getByRole("button", { name: "Thêm thứ cần" }).click()
  await expect(composer.getByRole("list", { name: "Những thứ cần" }).getByRole("listitem")).toHaveCount(2)

  // The server's filter refuses a phone number; its words show in the composer.
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(composer.getByRole("alert")).toHaveText("Nội dung có số điện thoại. Bạn bỏ số đó đi rồi gửi lại.")
  await page.waitForTimeout(400)
  await shot(page, info, "composer-filter-error", false)

  await composer
    .getByRole("textbox", { name: "Mô tả ý tưởng" })
    .fill("Một trang ghi ai đang giữ thiết bị nào. Đo bằng số lần phải hỏi trong nhóm chat.")
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(page.getByText("Đã đăng ý tưởng")).toBeVisible()
  await page.getByRole("button", { name: "Xem", exact: true }).click()

  const detail = page.getByTestId("idea-detail")
  await expect(detail.getByRole("heading", { name: title })).toBeVisible()
  await expect(detail.getByText("Danh sách thiết bị hiện có")).toBeVisible()

  // An upvote counts at once and stays after a reload.
  const vote = detail.getByTestId("vote-button").first()
  await expect(vote).toHaveAttribute("aria-pressed", "false")
  await expect(vote.getByTestId("vote-count")).toHaveText("0")
  await upvoteAndConfirm(page, vote, "1")
  await page.reload()
  await expect(detail.getByTestId("vote-button").first().getByTestId("vote-count")).toHaveText("1")

  // A guest cannot join: the page says why.
  await detail.getByRole("button", { name: "Tôi muốn tham gia" }).click()
  await expect(detail.getByText("Đăng nhập để tham gia, để người đăng biết liên hệ ai.")).toBeVisible()

  const commentText = "Nhóm mình có sẵn bảng kê thiết bị, mình gửi được."
  await detail.getByPlaceholder("Góp ý, hỏi thêm, hoặc nói bạn giúp được gì").fill(commentText)
  await detail.getByRole("button", { name: "Gửi", exact: true }).click()
  const comment = detail.getByTestId("comment").filter({ hasText: commentText })
  await expect(comment).toBeVisible()

  await comment.getByRole("button", { name: "Trả lời" }).click()
  await expect(comment.locator(".grid").filter({ has: page.locator("form") })).toHaveCSS("opacity", "1")
  await comment.getByPlaceholder("Góp ý, hỏi thêm, hoặc nói bạn giúp được gì").fill("Cảm ơn bạn, gửi giúp mình nhé.")
  await comment.getByRole("button", { name: "Gửi", exact: true }).click()
  await expect(comment.getByTestId("comment").filter({ hasText: "Cảm ơn bạn, gửi giúp mình nhé." })).toBeVisible()
  await expect(detail.getByRole("heading", { name: /Bình luận · 2/ })).toBeVisible()
  await shot(page, info, "idea-detail-comments")

  await detail.getByRole("button", { name: "Báo cáo" }).first().click()
  const dialog = page.getByRole("dialog", { name: "Báo cáo nội dung này?" })
  await dialog.getByRole("radio", { name: "Spam" }).click()
  await shot(page, info, "report-dialog")
  await dialog.getByRole("button", { name: "Gửi báo cáo" }).click()
  await expect(page.getByText("Đã gửi báo cáo, cảm ơn bạn.")).toBeVisible()
  await expect(dialog).toBeHidden()

  await comment.getByRole("button", { name: "Báo cáo" }).first().click()
  await dialog.getByRole("radio", { name: "Lộ thông tin cá nhân" }).click()
  await dialog.getByRole("button", { name: "Gửi báo cáo" }).click()
  await expect(page.getByText("Đã gửi báo cáo, cảm ơn bạn.").first()).toBeVisible()

  await keepVideo(page, info, "guest")
})

test("a vote shows hover, pending and voted, and rolls back when refused", async ({ page }, info) => {
  // Each project votes on a sample idea of its own, so the two do not move each other's count.
  const sample = info.project.name === "phone" ? "Tóm tắt góp ý của khách hàng" : "Nhắc lịch họp kèm tài liệu"
  // Searched for, as other specs post enough ideas to push it off the feed's first page.
  await page.goto(`/?sort=new&q=${encodeURIComponent(sample)}`)
  const card = page.getByTestId("feed").getByTestId("idea-card").filter({ hasText: sample })
  const vote = card.getByTestId("vote-button")
  await expect(vote).toBeVisible()
  const count = Number(await vote.getByTestId("vote-count").textContent())
  await frame(card, info, "vote", 0)
  await vote.hover()
  await page.waitForTimeout(250)
  await frame(card, info, "vote", 1)

  let release: () => void = () => {}
  const held = new Promise<void>((resolve) => (release = resolve))
  await page.route(/\/api\/ideas\/[^/]+\/vote$/, async (route) => {
    await held
    await route.continue()
  })
  await vote.click()
  // Pending: the count has moved already and the button waits.
  await expect(vote.getByTestId("vote-count")).toHaveText(String(count + 1))
  await expect(vote).toHaveAttribute("aria-busy", "true")
  await frame(card, info, "vote", 2)
  release()
  await expect(vote).not.toHaveAttribute("aria-busy", "true")
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await page.mouse.move(0, 0)
  await page.waitForTimeout(300)
  await frame(card, info, "vote", 3)
  await page.unroute(/\/api\/ideas\/[^/]+\/vote$/)

  // A refused unvote puts the count back.
  await page.route(/\/api\/ideas\/[^/]+\/vote$/, (route) =>
    route.fulfill({
      status: 429,
      contentType: "application/problem+json",
      json: { status: 429, code: "RATE_LIMITED", title: "Too Many Requests", detail: "Bạn thao tác nhanh quá." },
    }),
  )
  await vote.click()
  await expect(page.getByText("Bạn thao tác nhanh quá.")).toBeVisible()
  await expect(vote.getByTestId("vote-count")).toHaveText(String(count + 1))
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await page.unroute(/\/api\/ideas\/[^/]+\/vote$/)
  // Leave the sample idea as it was.
  await vote.click()
  await expect(vote.getByTestId("vote-count")).toHaveText(String(count))
  await keepVideo(page, info, "vote")
})

test("a signed-in member posts anonymously and joins an idea", async ({ page }, info) => {
  await signIn(page, info, "Trần Minh Anh")

  const composer = page.getByTestId("composer")
  await openComposer(page)
  await expect(composer.getByText("Mọi người sẽ thấy tên con vật thay cho tên bạn.")).toBeVisible()
  const title = unique(info, "Gợi ý người duyệt mã theo phần đã sửa")
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).fill(title)
  await composer.getByRole("combobox", { name: "Thuộc đề bài nào" }).click()
  await page.getByRole("option", { name: "Tự động hoá báo cáo tuần" }).click()
  await expect(composer.getByRole("combobox", { name: "Thuộc đề bài nào" })).toHaveValue("Tự động hoá báo cáo tuần")
  await composer.getByRole("checkbox", { name: "Đăng ẩn danh" }).click()
  await shot(page, info, "composer-member", false)
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(page.getByText("Đã đăng ý tưởng")).toBeVisible()
  await page.getByRole("button", { name: "Xem", exact: true }).click()

  const detail = page.getByTestId("idea-detail")
  await expect(detail.getByRole("heading", { name: title })).toBeVisible()
  // Posted anonymously: the page shows an animal nickname, never the member's name.
  await expect(detail).not.toContainText("Trần Minh Anh")
  await expect(detail.getByRole("link", { name: "Tự động hoá báo cáo tuần" }).first()).toBeVisible()

  await detail.getByRole("button", { name: "Tôi muốn tham gia" }).click()
  const joined = detail.getByRole("button", { name: "Đã tham gia. Bấm để rời" })
  await expect(joined).toBeVisible()
  await expect(detail.getByTestId("join-panel")).toContainText("Trần Minh Anh")
  await expect(detail.getByTestId("join-panel")).toContainText("Nhóm Sản phẩm")
  await joined.hover()
  await expect(joined).toContainText("Rời")
  await page.mouse.move(0, 0)
  await shot(page, info, "idea-detail-joined")

  await joined.click()
  await expect(detail.getByRole("button", { name: "Tôi muốn tham gia" })).toBeVisible()
  await expect(detail.getByTestId("join-panel")).not.toContainText("Trần Minh Anh")
})

test("a guest's upvote stays one upvote, and voted, after signing in", async ({ page }, info) => {
  await page.goto("/")
  const res = await page.request.post("/api/ideas", { data: { title: unique(info, "Lịch trực phòng họp theo tuần") } })
  expect(res.status(), await res.text()).toBe(201)
  const { id } = (await res.json()) as { id: string }

  await page.goto(`/ideas/${id}`)
  const vote = page.getByTestId("idea-detail").getByTestId("vote-button").first()
  await upvoteAndConfirm(page, vote, "1")

  await signIn(page, info, "Lê Thu Hà")
  await page.goto(`/ideas/${id}`)
  await expect(page.getByRole("button", { name: "Đăng nhập" })).toBeHidden()
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await expect(vote.getByTestId("vote-count")).toHaveText("1")
  await shot(page, info, "idea-detail-voted-after-sign-in")
})

test("signing in from an idea both the account and the guest upvoted shows one upvote", async ({
  page,
  playwright,
}, info) => {
  const email = `ha.both.${info.project.name}.${Date.now().toString(36)}@example.com`
  const account = await playwright.request.newContext({ baseURL: `http://localhost:${port}` })
  const session = await account.post("/api/auth/sessions", {
    data: { email, code: issueCode(email), session: "cookie" },
  })
  expect(session.ok(), await session.text()).toBe(true)
  const profile = await account.put("/api/accounts/me", { data: { displayName: "Lê Thu Hà", team: "Nhóm Sản phẩm" } })
  expect(profile.ok(), await profile.text()).toBe(true)
  const posted = await account.post("/api/ideas", { data: { title: unique(info, "Bảng trực phòng họp chung") } })
  expect(posted.status(), await posted.text()).toBe(201)
  const { id } = (await posted.json()) as { id: string }
  const voted = await account.put(`/api/ideas/${id}/vote`)
  expect(voted.ok(), await voted.text()).toBe(true)
  await account.dispose()

  await page.goto(`/ideas/${id}`)
  const vote = page.getByTestId("idea-detail").getByTestId("vote-button").first()
  await expect(vote.getByTestId("vote-count")).toHaveText("1")
  await upvoteAndConfirm(page, vote, "2")

  // Within the app, without a reload: the header's link, the form, and back to the idea.
  await page.getByRole("button", { name: "Đăng nhập" }).click()
  // The first sign-in deleted its challenge, so issuing a fresh code needs no wait.
  await page.getByRole("textbox", { name: "Mã đăng nhập" }).fill(await enterCode(page, email))
  await expect(page).toHaveURL(new RegExp(`/ideas/${id}$`))
  await expect(page.getByRole("button", { name: "Đăng nhập" })).toBeHidden()
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await expect(vote.getByTestId("vote-count")).toHaveText("1")
})

test("signing out clears the cached voted state without a reload", async ({ page }, info) => {
  const email = `nam.${info.project.name}.${Date.now().toString(36)}@example.com`
  await signInByApi(page.request, email)
  const profile = await page.request.put("/api/accounts/me", {
    data: { displayName: "Nguyễn Văn Nam", team: "Nhóm Sản phẩm" },
  })
  expect(profile.ok(), await profile.text()).toBe(true)
  const title = unique(info, "Danh sách thiết bị dùng chung")
  const res = await page.request.post("/api/ideas", { data: { title } })
  expect(res.status(), await res.text()).toBe(201)
  const { id } = (await res.json()) as { id: string }

  await page.goto(`/ideas/${id}`)
  const vote = page.getByTestId("idea-detail").getByTestId("vote-button").first()
  await vote.click()
  await expect(vote).toHaveAttribute("aria-pressed", "true")
  await expect(vote.getByTestId("vote-count")).toHaveText("1")

  await page.getByRole("button", { name: "Mở menu tài khoản" }).click()
  await page.getByRole("menuitem", { name: "Đăng xuất" }).click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole("button", { name: "Đăng nhập" })).toBeVisible()

  // Still inside the SPA, with no reload: the feed and the idea page both show not-voted.
  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill(title)
  const card = page.getByTestId("feed").getByTestId("idea-card").filter({ hasText: title })
  await expect(card).toBeVisible()
  await expect(card.getByTestId("vote-button")).toHaveAttribute("aria-pressed", "false")
  await expect(card.getByTestId("vote-count")).toHaveText("1")

  await card.getByRole("link", { name: title }).click()
  await expect(page).toHaveURL(new RegExp(`/ideas/${id}$`))
  await expect(vote).toHaveAttribute("aria-pressed", "false")
  await expect(vote.getByTestId("vote-count")).toHaveText("1")
  await shot(page, info, "idea-detail-after-sign-out")
})

test("a guest sets their own display name, posts and sees the Khách badge", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByTestId("feed").getByTestId("idea-card").first()).toBeVisible()
  const composer = page.getByTestId("composer")
  await openComposer(page)
  await expect(composer.getByText("Bài sẽ hiện dưới tên này.")).toBeVisible()

  await composer.getByRole("button", { name: "Tự đặt tên" }).click()
  const nameInput = composer.getByRole("textbox", { name: "Tên hiển thị của bạn" })
  await expect(nameInput).toBeVisible()
  await expect(composer.getByRole("button", { name: "Lưu", exact: true })).toBeVisible()
  await shot(page, info, "composer-custom-name-open", false)

  await nameInput.fill("Quản trị")
  await composer.getByRole("button", { name: "Lưu", exact: true }).click()
  await expect(composer.getByRole("alert")).toHaveText("Tên này dành cho hệ thống. Bạn chọn tên khác nhé.")
  await shot(page, info, "composer-custom-name-error", false)

  await nameInput.fill("Minh Khôi")
  await composer.getByRole("button", { name: "Lưu", exact: true }).click()
  await expect(composer.getByText(/Bạn đang là Minh Khôi/)).toBeVisible()

  const title = unique(info, "Ý tưởng dưới tên tự đặt")
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).fill(title)
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(page.getByText("Đã đăng ý tưởng")).toBeVisible()
  await page.getByRole("button", { name: "Xem", exact: true }).click()

  const detail = page.getByTestId("idea-detail")
  await expect(detail.getByRole("heading", { name: title })).toBeVisible()
  await expect(detail.getByText("Minh Khôi").first()).toBeVisible()
  await expect(detail.getByText("Khách", { exact: true }).first()).toBeVisible()

  const commentText = "Bình luận dưới tên tự đặt"
  await detail.getByPlaceholder("Góp ý, hỏi thêm, hoặc nói bạn giúp được gì").fill(commentText)
  await detail.getByRole("button", { name: "Gửi", exact: true }).click()
  const comment = detail.getByTestId("comment").filter({ hasText: commentText })
  await expect(comment.getByText("Minh Khôi")).toBeVisible()
  await expect(comment.getByText("Khách", { exact: true })).toBeVisible()
  await shot(page, info, "guest-custom-name-post")
})

test("a fresh guest sees the guest helper line in the comment box", async ({ page }) => {
  await page.goto("/")
  const firstCard = page.getByTestId("feed").getByTestId("idea-card").first()
  await expect(firstCard).toBeVisible()
  await firstCard.getByRole("heading").getByRole("link").click()
  await expect(page.getByTestId("idea-detail")).toBeVisible()
  await expect(page.getByText("Bạn chưa đăng nhập: bình luận hiện dưới tên khách.")).toBeVisible()
})

test("a signed-in member chooses an anonymous display name and posts without the Khách badge", async ({
  page,
}, info) => {
  const email = `bao.${info.project.name}.${Date.now().toString(36)}@example.com`
  await signInByApi(page.request, email)
  const profile = await page.request.put("/api/accounts/me", {
    data: { displayName: "Phạm Gia Bảo", team: "Nhóm Sản phẩm" },
  })
  expect(profile.ok(), await profile.text()).toBe(true)
  await page.goto("/")

  const composer = page.getByTestId("composer")
  await openComposer(page)
  await composer.getByRole("checkbox", { name: "Đăng ẩn danh" }).click()

  await expect(composer.getByText(/Bạn đang là /)).toBeVisible()
  await expect(composer.getByRole("button", { name: "Đổi tên khác" })).toBeVisible()
  await expect(composer.getByRole("button", { name: "Tự đặt tên" })).toBeVisible()
  await expect(composer.getByText("Bài sẽ hiện dưới tên này.")).toBeVisible()
  await shot(page, info, "composer-member-anon-ticked", false)

  await composer.getByRole("button", { name: "Tự đặt tên" }).click()
  const nameInput = composer.getByRole("textbox", { name: "Tên hiển thị của bạn" })
  await expect(nameInput).toBeVisible()
  await expect(composer.getByRole("button", { name: "Lưu", exact: true })).toBeVisible()
  await shot(page, info, "composer-member-anon-input-open", false)

  await nameInput.fill("Quản trị")
  await composer.getByRole("button", { name: "Lưu", exact: true }).click()
  await expect(composer.getByRole("alert")).toHaveText("Tên này dành cho hệ thống. Bạn chọn tên khác nhé.")
  await shot(page, info, "composer-member-anon-error", false)

  await nameInput.fill("Hải Âu Biển")
  await composer.getByRole("button", { name: "Lưu", exact: true }).click()
  await expect(composer.getByText(/Bạn đang là Hải Âu Biển/)).toBeVisible()

  const title = unique(info, "Ý tưởng ẩn danh có tên tự đặt")
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).fill(title)
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(page.getByText("Đã đăng ý tưởng")).toBeVisible()
  await page.getByRole("button", { name: "Xem", exact: true }).click()

  const detail = page.getByTestId("idea-detail")
  await expect(detail.getByRole("heading", { name: title })).toBeVisible()
  await expect(detail.getByText("Hải Âu Biển").first()).toBeVisible()
  await expect(detail).not.toContainText("Phạm Gia Bảo")
  await expect(detail.getByText("Khách", { exact: true })).toHaveCount(0)
  await shot(page, info, "member-anon-custom-name-post")
})

test("the feed shows a Xem thêm button that loads the next page and disappears at the end", async ({ page }, info) => {
  await page.route(feedApi, async (route) => {
    const url = new URL(route.request().url())
    if (url.searchParams.get("cursor") === "page-2") {
      await route.fulfill({
        json: {
          items: [
            {
              id: "00000000-0000-0000-0000-000000000099",
              title: "Ý tưởng ở trang hai",
              description: "Tải từ nút Xem thêm.",
              needs: [],
              status: "new",
              author: { kind: "nickname", name: "Cáo Xanh", team: "", guest: true },
              anonymous: false,
              voteCount: 4,
              commentCount: 0,
              joinCount: 0,
              voted: false,
              hidden: false,
              createdAt: "2026-12-15T00:00:00Z",
            },
          ],
        },
      })
      return
    }
    const res = await route.fetch()
    const body = (await res.json()) as { items?: Record<string, unknown>[]; facets?: unknown }
    const seed = body.items?.[0] ?? {
      id: "00000000-0000-0000-0000-000000000001",
      title: "Ý tưởng trang một",
      description: "Mô tả trang một.",
      needs: [],
      status: "new",
      author: { kind: "nickname", name: "Mèo Mun", team: "", guest: true },
      anonymous: false,
      voteCount: 2,
      commentCount: 0,
      joinCount: 0,
      voted: false,
      hidden: false,
      createdAt: "2026-12-15T00:00:00Z",
    }
    // Ten items keep the sentinel below the initial viewport so the button is visible before auto-loading fires.
    const items = Array.from({ length: 10 }, (_, i) => ({
      ...seed,
      id: `00000000-0000-0000-0000-0000000000${String(i + 10)}`,
      title: i === 0 ? String(seed.title) : `Ý tưởng trang một số ${i + 1}`,
    }))
    await route.fulfill({ response: res, json: { ...body, items, nextCursor: "page-2" } })
  })

  await page.goto("/")
  const feed = page.getByTestId("feed")
  await expect(feed.getByTestId("idea-card")).toHaveCount(10)
  const more = page.getByRole("button", { name: "Xem thêm" })
  await expect(more).toBeVisible()
  const moreBox = await more.boundingBox()
  await viewportShot(page, info, "feed-load-more", moreBox!.y + moreBox!.height + 40 - page.viewportSize()!.height)

  // Focus without scrolling so the sentinel does not race the keyboard activation of Xem thêm.
  await more.evaluate((el) =>
    (el as { focus: (opts?: { preventScroll?: boolean }) => void }).focus({ preventScroll: true }),
  )
  await expect(more).toBeFocused()
  await page.keyboard.press("Enter")
  await expect(feed.getByText("Ý tưởng ở trang hai")).toBeVisible()
  await expect(more).toHaveCount(0)
})

test("the feed shows per-status counts in the filter panel and announces the total", async ({ page }, info) => {
  await page.goto("/")
  const feed = page.getByTestId("feed")
  await expect(feed.getByTestId("idea-card").first()).toBeVisible()

  const statusLine = page.getByTestId("feed-result-count")
  await expect(statusLine).toHaveRole("status")
  await expect(statusLine).toContainText(/\d+ ý tưởng/)

  if (info.project.name === "phone") {
    await page.getByRole("button", { name: "Lọc ý tưởng" }).click()
    await expect(page.getByRole("dialog", { name: "Lọc ý tưởng" })).toBeVisible()
  }
  const newPill = page.getByRole("button", { name: /^Mới \d+$/ })
  const plannedPill = page.getByRole("button", { name: /^Đã lên kế hoạch \d+$/ })
  await expect(newPill).toBeVisible()
  await expect(plannedPill).toBeVisible()
  if (info.project.name === "desktop") await newPill.scrollIntoViewIfNeeded()
  await viewportShot(page, info, "feed-status-counts")

  await plannedPill.click()
  await expect(page).toHaveURL(/status=planned/)
  await expect(statusLine).toHaveText("1 ý tưởng")
  if (info.project.name === "phone") {
    await page.getByRole("button", { name: "Lọc ý tưởng" }).click()
  }
  await expect(newPill).toBeVisible()
})

test("the feed keeps the previous list dimmed with a loading bar while filtering", async ({ page }, info) => {
  await page.goto("/")
  const feed = page.getByTestId("feed")
  await expect(feed.getByTestId("idea-card").first()).toBeVisible()
  const firstTitle = await feed.getByTestId("idea-card").first().textContent()

  let release!: () => void
  const held = new Promise<void>((resolve) => {
    release = resolve
  })
  let sawSortRequest = false
  await page.route(feedApi, async (route) => {
    const url = new URL(route.request().url())
    if (url.searchParams.get("sort") === "top") {
      sawSortRequest = true
      await held
    }
    await route.continue()
  })

  await page.getByRole("button", { name: "Nhiều upvote" }).click()
  await expect.poll(() => sawSortRequest).toBe(true)

  const region = page.getByTestId("feed-region")
  await expect(region).toHaveAttribute("aria-busy", "true")
  await expect(region).toHaveClass(/opacity-60/)
  await expect(page.getByTestId("feed-loading-bar")).toBeVisible()
  await expect(feed.getByTestId("idea-card").first()).toBeVisible()
  await expect(page.getByTestId("idea-card-skeleton")).toHaveCount(0)
  await expect(feed.getByTestId("idea-card").first()).toHaveText(firstTitle!)
  await page.waitForTimeout(200)
  await feed.getByTestId("idea-card").first().scrollIntoViewIfNeeded()
  await viewportShot(page, info, "feed-filtering")

  release()
  await expect(region).toHaveAttribute("aria-busy", "false")
  await expect(feed.getByTestId("idea-card").first()).toContainText("Hỏi đáp quy trình bằng tiếng Việt")
})

test("a search with no hits offers to open the composer prefilled with the query", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByTestId("feed").getByTestId("idea-card").first()).toBeVisible()

  const query = "ý tưởng chưa có bao giờ"
  await page.getByRole("searchbox", { name: "Tìm ý tưởng" }).fill(query)
  await expect(page).toHaveURL(/q=/)
  const empty = page.getByTestId("feed-empty")
  await expect(empty).toContainText(`Không có ý tưởng nào khớp “${query}”.`)
  const createBtn = empty.getByRole("button", { name: "Đăng ý tưởng này" })
  await expect(createBtn).toBeVisible()
  await empty.scrollIntoViewIfNeeded()
  await viewportShot(page, info, "feed-search-empty")

  await createBtn.click()
  const titleInput = page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" })
  await expect(titleInput).toBeFocused()
  await expect(titleInput).toHaveValue(query)
})

test("a new search after an empty search does not offer to post before the response arrives", async ({ page }) => {
  await page.goto("/")
  await expect(page.getByTestId("feed").getByTestId("idea-card").first()).toBeVisible()

  const searchbox = page.getByRole("searchbox", { name: "Tìm ý tưởng" })
  await searchbox.fill("ý tưởng chưa có bao giờ")
  await expect(page.getByTestId("feed-empty").getByRole("button", { name: "Đăng ý tưởng này" })).toBeVisible()

  const existing = "Hỏi đáp quy trình bằng tiếng Việt"
  let release!: () => void
  const held = new Promise<void>((resolve) => {
    release = resolve
  })
  let sawExistingRequest = false
  await page.route(feedApi, async (route) => {
    const url = new URL(route.request().url())
    if (url.searchParams.get("q") === existing) {
      sawExistingRequest = true
      await held
    }
    await route.continue()
  })

  await searchbox.fill(existing)
  await expect.poll(() => sawExistingRequest).toBe(true)
  await expect(page.getByRole("button", { name: "Đăng ý tưởng này" })).toHaveCount(0)

  release()
  await expect(page.getByTestId("feed").getByTestId("idea-card").first()).toContainText(existing)
})

test("a failed next-page fetch keeps loaded items and shows a retry under them", async ({ page }, info) => {
  let failSecondPage = true
  await page.route(feedApi, async (route) => {
    const url = new URL(route.request().url())
    if (url.searchParams.get("cursor") === "page-2") {
      if (failSecondPage) {
        await route.fulfill({
          status: 500,
          contentType: "application/problem+json",
          json: { title: "Internal Server Error", detail: "Lỗi máy chủ tạm thời" },
        })
        return
      }
      await route.fulfill({
        json: {
          items: [
            {
              id: "00000000-0000-0000-0000-000000000099",
              title: "Ý tưởng sau khi thử lại",
              description: "Đã tải được trang hai.",
              needs: [],
              status: "new",
              author: { kind: "nickname", name: "Sóc Nâu", team: "", guest: true },
              anonymous: false,
              voteCount: 1,
              commentCount: 0,
              joinCount: 0,
              voted: false,
              hidden: false,
              createdAt: "2026-12-15T00:00:00Z",
            },
          ],
        },
      })
      return
    }
    const res = await route.fetch()
    const body = (await res.json()) as { items?: Record<string, unknown>[]; facets?: unknown }
    const seed = body.items?.[0] ?? {
      id: "00000000-0000-0000-0000-000000000001",
      title: "Ý tưởng trang một",
      description: "Mô tả trang một.",
      needs: [],
      status: "new",
      author: { kind: "nickname", name: "Mèo Mun", team: "", guest: true },
      anonymous: false,
      voteCount: 2,
      commentCount: 0,
      joinCount: 0,
      voted: false,
      hidden: false,
      createdAt: "2026-12-15T00:00:00Z",
    }
    const items = Array.from({ length: 10 }, (_, i) => ({
      ...seed,
      id: `00000000-0000-0000-0000-0000000000${String(i + 10)}`,
      title: i === 0 ? String(seed.title) : `Ý tưởng trang một số ${i + 1}`,
    }))
    await route.fulfill({ response: res, json: { ...body, items, nextCursor: "page-2" } })
  })

  await page.goto("/")
  const feed = page.getByTestId("feed")
  await expect(feed.getByTestId("idea-card")).toHaveCount(10)

  // Scroll to the bottom card so the sentinel triggers the second page fetch.
  await feed.getByTestId("idea-card").last().scrollIntoViewIfNeeded()
  const nextError = page.getByTestId("feed-next-page-error")
  await expect(nextError).toBeVisible()
  await expect(feed.getByTestId("idea-card")).toHaveCount(10)
  await nextError.scrollIntoViewIfNeeded()
  await viewportShot(page, info, "feed-next-page-error")

  failSecondPage = false
  await nextError.getByRole("button", { name: "Thử lại" }).click()
  await expect(feed.getByText("Ý tưởng sau khi thử lại")).toBeVisible()
  await expect(nextError).toHaveCount(0)
})

test("a member with an empty display name shows their email local part on named posts and comments", async ({
  page,
}, info) => {
  const local = `lan.nguyen.${info.project.name}.${Date.now().toString(36)}`
  await signInByApi(page.request, `${local}@example.com`)
  await page.goto("/")

  const composer = page.getByTestId("composer")
  await openComposer(page)
  const title = unique(info, "Ý tưởng thành viên chưa đặt tên")
  await page.getByRole("textbox", { name: "Tên ý tưởng, ngắn gọn" }).fill(title)
  await composer.getByRole("button", { name: "Đăng", exact: true }).click()
  await expect(page.getByText("Đã đăng ý tưởng")).toBeVisible()
  await page.getByRole("button", { name: "Xem", exact: true }).click()

  const detail = page.getByTestId("idea-detail")
  await expect(detail.getByRole("heading", { name: title })).toBeVisible()
  await expect(detail.getByText(local, { exact: true }).first()).toBeVisible()
  await expect(detail).not.toContainText("@example.com")
  await expect(detail.getByText("Khách", { exact: true })).toHaveCount(0)

  const commentText = "Bình luận dưới tên mặc định từ email"
  await detail.getByPlaceholder("Góp ý, hỏi thêm, hoặc nói bạn giúp được gì").fill(commentText)
  await detail.getByRole("button", { name: "Gửi", exact: true }).click()
  const comment = detail.getByTestId("comment").filter({ hasText: commentText })
  await expect(comment.getByText(local, { exact: true })).toBeVisible()
  await expect(comment).not.toContainText("@example.com")
  await expect(comment.getByText("Khách", { exact: true })).toHaveCount(0)
  await shot(page, info, "member-empty-name-post")
})

// keepVideo copies the page's recording under test-results/videos, for the pull request.
async function keepVideo(page: Page, info: TestInfo, name: string) {
  const video = page.video()
  if (!video) return
  await page.close()
  mkdirSync("test-results/videos", { recursive: true })
  copyFileSync(await video.path(), `test-results/videos/${info.project.name}-${name}.webm`)
}
