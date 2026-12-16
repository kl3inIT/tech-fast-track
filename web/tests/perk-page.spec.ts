import { expect, test, type Page, type TestInfo } from "@playwright/test"

import { grantAdmin, runSQL } from "./fasttrack.ts"
import { shot, signInByApi, uniqueEmail } from "./support.ts"

// Questions in the shape the owner loads them, the partner platform's own: a line of text, the work email filled
// from the account, a country, choices with a typed "Other", one choice, a consent with its help, and a paragraph kept
// before types (multiline only).
const questions = [
  {
    id: "q-company",
    label: "Company name",
    type: "text",
    help: null,
    options: [],
    other: false,
    required: true,
    fill: "company",
    multiline: false,
    accountEmail: false,
  },
  {
    id: "q-email",
    label: "Work email",
    type: "email",
    help: null,
    options: [],
    other: false,
    required: true,
    fill: "email",
    multiline: false,
    accountEmail: true,
  },
  {
    id: "q-country",
    label: "Country",
    type: "country",
    help: null,
    options: [],
    other: false,
    required: true,
    fill: "country",
    multiline: false,
    accountEmail: false,
  },
  {
    id: "q-cloud",
    label: "Which clouds are you on?",
    type: "choices",
    help: null,
    options: ["Cloud A", "Cloud B", "Cloud C"],
    other: true,
    required: true,
    fill: null,
    multiline: false,
    accountEmail: false,
  },
  {
    id: "q-stage",
    label: "Stage",
    type: "choice",
    help: null,
    options: ["Idea", "Live"],
    other: false,
    required: true,
    fill: null,
    multiline: false,
    accountEmail: false,
  },
  {
    id: "q-ok",
    label: "I agree to share these details",
    type: "consent",
    help: "They are passed on to the partner as they are.",
    options: [],
    other: false,
    required: true,
    fill: null,
    multiline: false,
    accountEmail: false,
  },
  {
    id: "q-notes",
    label: "Anything else",
    help: null,
    options: [],
    other: false,
    required: false,
    fill: null,
    multiline: true,
    accountEmail: false,
  },
]

async function shots(page: Page, info: TestInfo, name: string) {
  await shot(page, info, name)
  await page.emulateMedia({ colorScheme: "dark" })
  await shot(page, info, `${name}-dark`)
  await page.emulateMedia({ colorScheme: "light" })
}

test("a perk's page shows it in full, its dialog asks its questions, and an admin reads and downloads the answers", async ({
  page,
  browser,
}, info) => {
  test.slow()
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const perkName = `Gói credit đám mây ${tok}`
  const adminEmail = `e2e.perk.page.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)

  const created = await page.request.post("/api/admin/perks", {
    data: {
      name: perkName,
      offer: "Tới 5.000 USD credit",
      category: "Cloud & AI",
      description: "Credit đám mây cho nhóm đang chạy thử sản phẩm. Đơn được đối tác xét duyệt theo tiêu chí của họ.",
      steps: ["Gửi yêu cầu kèm thông tin nhóm", "Ban tổ chức xét và gửi sang đối tác", "Đối tác duyệt và cấp credit"],
      about:
        "Gói credit dùng cho máy chủ, cơ sở dữ liệu và các mô hình AI trên nền tảng đám mây của đối tác.\n\nCredit mở dần theo mức dùng, tối đa 5.000 USD trong 12 tháng.",
      terms: "Đối tác quyết định mức credit. Credit không đổi ra tiền mặt và hết hạn sau 12 tháng.",
      termsUrl: "https://example.com/terms",
    },
  })
  expect(created.status(), await created.text()).toBe(201)
  const perk = await created.json()
  runSQL("UPDATE perk_perks SET questions = $2::jsonb WHERE id = $1", perk.id, JSON.stringify(questions))

  // A member opens the page from the card and asks.
  const memberEmail = uniqueEmail(info, "perk.page")
  const context = await browser.newContext({ baseURL: info.project.use.baseURL, viewport: info.project.use.viewport })
  await signInByApi(context.request, memberEmail)
  const member = await context.newPage()
  await member.goto("/perks")
  await member.getByLabel("Tìm perk").fill(tok)
  await member.getByRole("link", { name: perkName }).click()
  await expect(member).toHaveURL(new RegExp(`/perks/${perk.id}$`))
  await expect(member.getByRole("heading", { name: perkName, level: 1 })).toBeVisible()
  await expect(member.getByText("Credit mở dần theo mức dùng")).toBeVisible()
  await expect(member.getByRole("heading", { name: "Cách nhận" })).toBeVisible()
  await expect(member.getByRole("link", { name: "Đọc điều khoản đầy đủ" })).toHaveAttribute(
    "href",
    "https://example.com/terms",
  )
  await shots(member, info, "perk-page")

  await member.getByRole("button", { name: "Xin perk" }).click()
  const dialog = member.getByRole("dialog")
  await expect(dialog.getByLabel("Dùng cho ý tưởng nào")).toBeVisible()
  await expect(dialog.getByLabel("Work email")).toHaveValue(memberEmail)
  await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Chạy thử dịch vụ đặt lịch trên máy chủ của đối tác.")
  await dialog.getByRole("button", { name: "Xin perk" }).click()
  // Required questions left blank are refused before anything is sent.
  await expect(dialog.getByText("Bạn trả lời câu này.").first()).toBeVisible()
  await expect(dialog.getByText("Bạn đánh dấu để đồng ý.")).toBeVisible()
  await shots(member, info, "perk-dialog-questions-required")

  await dialog.getByLabel("Company name").fill("Nhóm Mẫu")
  await dialog.getByLabel("Country").fill("Việt")
  await member.getByRole("option", { name: "Việt Nam" }).click()
  await dialog.getByRole("checkbox", { name: "Cloud C" }).check()
  await dialog.getByRole("checkbox", { name: "Khác" }).check()
  await dialog.getByLabel("Câu trả lời khác cho “Which clouds are you on?”").fill("Máy chủ riêng")
  await dialog.getByRole("combobox", { name: "Stage" }).click()
  await member.getByRole("option", { name: "Live" }).click()
  await dialog.getByRole("checkbox", { name: "I agree to share these details" }).check()
  await dialog.getByLabel("Anything else").fill("Cần thêm hướng dẫn cài đặt.")
  await shots(member, info, "perk-dialog-questions")
  await dialog.getByRole("button", { name: "Xin perk" }).click()
  await expect(member.getByText("Đã gửi yêu cầu. Bạn sẽ nhận email khi có kết quả.")).toBeVisible()
  await expect(dialog).toBeHidden()
  await expect(member.getByRole("button", { name: "Đang xử lý" })).toBeVisible()
  await context.close()

  // The admin opens the request with its answers, and downloads the perk's requests.
  await page.goto(`/admin/perk-requests?perk=${perk.id}`)
  const row = page.getByRole("row").filter({ hasText: memberEmail })
  await row.getByRole("button", { name: "Xem" }).click()
  const sheet = page.getByRole("dialog")
  await expect(sheet.getByText("Company name")).toBeVisible()
  await expect(sheet.getByText("Nhóm Mẫu")).toBeVisible()
  await expect(sheet.getByText("Việt Nam")).toBeVisible()
  await expect(sheet.getByText(/Cloud C\s+Máy chủ riêng/)).toBeVisible()
  await shots(page, info, "admin-perk-request-answers")
  await page.keyboard.press("Escape")

  const xlsx = page.getByRole("link", { name: "Tải XLSX" })
  await expect(xlsx).toHaveAttribute("href", `/api/admin/perks/${perk.id}/requests/export?format=xlsx`)
  const csv = await page.request.get(`/api/admin/perks/${perk.id}/requests/export?format=csv`)
  expect(csv.status()).toBe(200)
  const text = await csv.text()
  for (const label of ["Company name", "Work email", "Country", "Which clouds are you on?", "Stage"])
    expect(text).toContain(label)
  expect(text).toContain("Vietnam")
  expect(text).toContain(memberEmail)
  await shots(page, info, "admin-perk-requests-export")
})

test("a perk without questions asks only the idea and the purpose", async ({ page }, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const adminEmail = `e2e.perk.plain.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)
  const created = await page.request.post("/api/admin/perks", { data: { name: `Giờ tư vấn ${tok}` } })
  expect(created.status(), await created.text()).toBe(201)
  const perk = await created.json()

  await page.goto(`/perks/${perk.id}`)
  await page.getByRole("button", { name: "Xin perk" }).click()
  const dialog = page.getByRole("dialog")
  await expect(dialog.getByLabel("Bạn sẽ dùng để làm gì")).toBeVisible()
  // The idea's search and the purpose, nothing more.
  await expect(dialog.getByRole("textbox")).toHaveCount(1)
  await expect(dialog.getByRole("combobox")).toHaveCount(1)
  await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Hỏi cách đo số giờ tiết kiệm.")
  await dialog.getByRole("button", { name: "Xin perk" }).click()
  await expect(page.getByText("Đã gửi yêu cầu. Bạn sẽ nhận email khi có kết quả.")).toBeVisible()

  // An unknown perk says so.
  await page.goto("/perks/00000000-0000-7000-8000-000000000000")
  await expect(page.getByText("Không tìm thấy perk này")).toBeVisible()
})

test("a perk's page shows an admin's edit when the admin comes back to it in the same visit", async ({
  page,
}, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const perkName = `Giờ cố vấn ${tok}`
  const adminEmail = `e2e.perk.edit.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)
  const created = await page.request.post("/api/admin/perks", {
    data: { name: perkName, about: "Một buổi cố vấn với người làm sản phẩm." },
  })
  expect(created.status(), await created.text()).toBe(201)
  const perk = await created.json()

  await page.goto(`/perks/${perk.id}`)
  await expect(page.getByText("Một buổi cố vấn với người làm sản phẩm.")).toBeVisible()

  await page.getByRole("button", { name: "Mở menu tài khoản" }).click()
  await page.getByRole("menuitem", { name: "Quản trị" }).click()
  if (info.project.name === "phone") await page.getByRole("button", { name: "Toggle Sidebar" }).click()
  await page.getByRole("link", { name: "Perk", exact: true }).click()
  await page.getByRole("row").filter({ hasText: perkName }).getByRole("button", { name: "Sửa" }).click()
  await page.getByLabel("Giới thiệu").fill("Hai buổi cố vấn với người làm sản phẩm.")
  await page.getByRole("button", { name: "Lưu perk" }).click()
  await expect(page.getByText("Đã lưu perk")).toBeVisible()

  await page.goBack()
  await page.goBack()
  await expect(page).toHaveURL(new RegExp(`/perks/${perk.id}$`))
  await expect(page.getByText("Hai buổi cố vấn với người làm sản phẩm.")).toBeVisible()
})

test("dialog focuses the first choice on a required choices error and the other input with aria-invalid when blank", async ({
  page,
}, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const adminEmail = `e2e.perk.focus.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)

  const created = await page.request.post("/api/admin/perks", { data: { name: `Perk focus ${tok}` } })
  expect(created.status(), await created.text()).toBe(201)
  const perk = await created.json()
  runSQL(
    "UPDATE perk_perks SET questions = $2::jsonb WHERE id = $1",
    perk.id,
    JSON.stringify([
      {
        id: "q-cloud",
        label: "Which clouds are you on?",
        type: "choices",
        help: null,
        options: ["Cloud A", "Cloud B"],
        other: true,
        required: true,
        fill: null,
        multiline: false,
        accountEmail: false,
      },
      {
        id: "q-stage",
        label: "Stage",
        type: "choice",
        help: null,
        options: ["Idea", "Live"],
        other: true,
        required: true,
        fill: null,
        multiline: false,
        accountEmail: false,
      },
    ]),
  )

  await page.goto(`/perks/${perk.id}`)
  await page.getByRole("button", { name: "Xin perk" }).click()
  const dialog = page.getByRole("dialog")
  await dialog.getByLabel("Bạn sẽ dùng để làm gì").fill("Kiểm tra focus khi thiếu lựa chọn.")

  await dialog.getByRole("button", { name: "Xin perk" }).click()
  await expect(dialog.getByRole("checkbox", { name: "Cloud A" })).toBeFocused()

  await dialog.getByRole("checkbox", { name: "Khác" }).check()
  await dialog.getByRole("button", { name: "Xin perk" }).click()
  const choicesOther = dialog.getByLabel("Câu trả lời khác cho “Which clouds are you on?”")
  await expect(choicesOther).toBeFocused()
  await expect(choicesOther).toHaveAttribute("aria-invalid", "true")
  await shots(page, info, "perk-dialog-choices-other-error")

  await choicesOther.fill("Cloud riêng")
  await dialog.getByRole("combobox", { name: "Stage" }).click()
  await page.getByRole("option", { name: "Khác" }).click()
  await dialog.getByRole("button", { name: "Xin perk" }).click()
  const choiceOther = dialog.getByLabel("Câu trả lời khác cho “Stage”")
  await expect(choiceOther).toBeFocused()
  await expect(choiceOther).toHaveAttribute("aria-invalid", "true")
  await shots(page, info, "perk-dialog-choice-other-error")
})

test("admin perk requests export links encode the perk id", async ({ page }, info) => {
  const adminEmail = `e2e.perk.export.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)

  const rawId = "a/b?c#d"
  await page.goto(`/admin/perk-requests?perk=${encodeURIComponent(rawId)}`)
  await expect(page.getByRole("link", { name: "Tải XLSX" })).toHaveAttribute(
    "href",
    `/api/admin/perks/${encodeURIComponent(rawId)}/requests/export?format=xlsx`,
  )
  await expect(page.getByRole("link", { name: "Tải CSV" })).toHaveAttribute(
    "href",
    `/api/admin/perks/${encodeURIComponent(rawId)}/requests/export?format=csv`,
  )
})
