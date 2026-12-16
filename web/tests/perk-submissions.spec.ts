import { expect, test, type Page, type TestInfo } from "@playwright/test"

import { grantAdmin } from "./fasttrack.ts"
import { signInByApi, uniqueEmail } from "./support.ts"

// Screenshots of issue #56's screens at the project's viewport (1440x900 or 390x844), not the full page.
async function view(page: Page, info: TestInfo, name: string) {
  await page.screenshot({ path: `test-results/screens/${info.project.name}-${name}.png`, animations: "disabled" })
}

function tokenOf(info: TestInfo) {
  return `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
}

test("a guest signs in to suggest a perk, fixes the form, sends it and reads it under Đề xuất của tôi", async ({
  page,
}, info) => {
  const tok = tokenOf(info)
  const name = `Kho ảnh thử ${tok}`
  const link = `https://example.com/kho-anh/${tok}`

  await page.goto("/perks")
  await page.getByRole("button", { name: "Đề xuất perk" }).click()
  await expect(page).toHaveURL(/\/sign-in\?.*reason=submit/)
  await expect(page.getByText("Đăng nhập để đề xuất perk")).toBeVisible()

  // Signed in by API, as the code form's sends count against the network's sign-in limit; the page's redirect
  // brings the member back to the open form.
  await expect(page).toHaveURL(/redirect=%2Fperks%3Fsubmit%3Dtrue/)
  await signInByApi(page.request, uniqueEmail(info, "perk.suggester"))
  await page.goto("/perks?submit=true")
  const dialog = page.getByRole("dialog", { name: "Đề xuất perk" })

  // Back on the perks page, the form is open.
  await expect(page).toHaveURL(/\/perks\?.*submit=true/)
  await expect(dialog).toBeVisible()
  await expect(dialog.getByLabel("Điều kiện áp dụng")).toHaveCount(0)
  await expect(dialog.getByLabel("Cách nhận")).toHaveCount(0)
  await view(page, info, "submit-empty")

  await dialog.getByLabel("Liên kết ưu đãi").fill("http://example.com")
  await dialog.getByRole("button", { name: "Gửi đề xuất" }).click()
  await expect(dialog.getByText("Bạn ghi tên nhà cung cấp hoặc perk.")).toBeVisible()
  await expect(dialog.getByText("Bạn ghi ưu đãi, ví dụ: Miễn phí 3 tháng.")).toBeVisible()
  await expect(dialog.getByText("Liên kết phải bắt đầu bằng https://.")).toBeVisible()
  await expect(dialog.getByLabel("Tên nhà cung cấp / perk")).toBeFocused()
  await view(page, info, "submit-errors")

  await dialog.getByLabel("Tên nhà cung cấp / perk").fill(name)
  await dialog.getByLabel("Ưu đãi", { exact: true }).fill("Miễn phí 6 tháng gói nhóm")
  await dialog.getByLabel("Liên kết ưu đãi").fill(link)
  await dialog.getByLabel("Mô tả ngắn").fill("Kho ảnh và video có bản quyền cho bản mẫu.")
  await dialog.getByLabel("Nhóm").fill("Thiết kế")
  await dialog.getByLabel("Ghi chú cho quản trị viên").fill("Hãng đăng ưu đãi này ở trang khởi nghiệp của họ.")
  await dialog.getByRole("button", { name: "Gửi đề xuất" }).click()

  await expect(page.getByText("Đã gửi đề xuất, quản trị viên sẽ xem xét")).toBeVisible()
  await expect(dialog).toBeHidden()
  await expect(page).toHaveURL(/view=submissions/)
  const mine = page.getByTestId("my-perk-submissions")
  const item = mine.getByRole("listitem").filter({ hasText: name })
  await expect(item.getByText("Chờ duyệt")).toBeVisible()
  await view(page, info, "submit-success")

  // The same page again, written another way, is refused at the link.
  await page.getByRole("button", { name: "Đề xuất perk" }).click()
  await dialog.getByLabel("Tên nhà cung cấp / perk").fill(`${name} lần hai`)
  await dialog.getByLabel("Ưu đãi", { exact: true }).fill("Miễn phí 6 tháng")
  await dialog.getByLabel("Liên kết ưu đãi").fill(`${link}/?utm_source=ban-be`)
  await dialog.getByRole("button", { name: "Gửi đề xuất" }).click()
  await expect(dialog.getByText("Ưu đãi có liên kết này đã có trên trang hoặc đang chờ duyệt.")).toBeVisible()
})

test("an admin approves one submission into a coming-soon perk and declines another with a reason", async ({
  page,
  browser,
}, info) => {
  test.slow()
  const tok = tokenOf(info)
  const names = [`Máy chủ GPU ${tok}`, `Thư viện mẫu ${tok}`]

  // A member with a display name submits two perks.
  const { baseURL, viewport, userAgent, deviceScaleFactor, isMobile, hasTouch } = info.project.use
  const member = await browser.newContext({ baseURL, viewport, userAgent, deviceScaleFactor, isMobile, hasTouch })
  await signInByApi(member.request, uniqueEmail(info, "perk.submitter"))
  const named = await member.request.put("/api/accounts/me", { data: { displayName: "Ngô Minh Châu", team: "" } })
  expect(named.status(), await named.text()).toBe(200)
  for (const [i, name] of names.entries()) {
    const res = await member.request.post("/api/perks/submissions", {
      data: {
        name,
        offer: i === 0 ? "200 USD credit" : "Miễn phí 1 năm",
        termsUrl: `https://example.org/${tok}/${i}`,
        submitterNote: i === 0 ? "Mình đã dùng thử, ưu đãi còn hạn." : "",
      },
    })
    expect(res.status(), await res.text()).toBe(201)
  }

  const adminEmail = `e2e.perk.submissions.admin.${info.project.name}@example.com`
  grantAdmin(adminEmail)
  await signInByApi(page.request, adminEmail)
  await page.goto("/admin/perks?tab=submissions")
  const tab = page.getByRole("tab", { name: /Đề xuất chờ duyệt/ })
  await expect(tab).toHaveAttribute("aria-selected", "true")
  await expect(page.getByTestId("pending-submissions")).toBeVisible()

  const approved = page.getByRole("row").filter({ hasText: names[0] })
  const declined = page.getByRole("row").filter({ hasText: names[1] })
  await expect(approved.getByText("Ngô Minh Châu")).toBeVisible()
  await expect(approved.getByText("Mình đã dùng thử, ưu đãi còn hạn.")).toBeVisible()
  await approved.scrollIntoViewIfNeeded()
  await view(page, info, "admin-queue")

  await approved.getByRole("button", { name: "Duyệt" }).click()
  await page.getByRole("alertdialog").getByRole("button", { name: "Duyệt" }).click()
  await expect(page.getByText("Đã duyệt đề xuất. Perk đang ở trạng thái Sắp có.")).toBeVisible()
  await expect(approved.getByText("Đã duyệt")).toBeVisible()
  await expect(approved.getByRole("button", { name: "Sửa perk" })).toBeVisible()
  await approved.getByRole("button", { name: "Sửa perk" }).scrollIntoViewIfNeeded()
  await view(page, info, "admin-approved")

  // The edit link opens the new coming-soon perk's form, where the admin finishes it.
  await approved.getByRole("button", { name: "Sửa perk" }).click()
  await expect(page).toHaveURL(/edit=/)
  const sheet = page.getByRole("dialog", { name: "Sửa perk" })
  await expect(sheet.getByLabel("Tên perk")).toHaveValue(names[0])
  await expect(sheet.getByLabel("Ưu đãi", { exact: true })).toHaveValue("200 USD credit")
  await view(page, info, "admin-approved-edit")
  await page.keyboard.press("Escape")
  await expect(sheet).toBeHidden()

  await declined.getByRole("button", { name: "Từ chối" }).click()
  const decline = page.getByRole("alertdialog")
  await decline.getByLabel("Lý do").fill("Ngắn")
  await decline.getByRole("button", { name: "Từ chối" }).click()
  await expect(decline.getByText("Bạn ghi lý do từ chối, ít nhất 10 ký tự.")).toBeVisible()
  // Cancelling clears what was typed and the error.
  await decline.getByRole("button", { name: "Huỷ" }).click()
  await expect(decline).toBeHidden()
  await declined.getByRole("button", { name: "Từ chối" }).click()
  await expect(decline).toBeVisible()
  await view(page, info, "admin-decline-reopened")
  await expect(decline.getByLabel("Lý do")).toHaveValue("")
  await expect(decline.getByText("Bạn ghi lý do từ chối, ít nhất 10 ký tự.")).toBeHidden()
  await decline.getByLabel("Lý do").fill("Ưu đãi này chỉ dành cho khách ở nước ngoài.")
  await view(page, info, "admin-decline")
  await decline.getByRole("button", { name: "Từ chối" }).click()
  await expect(page.getByText("Đã từ chối đề xuất")).toBeVisible()
  await expect(declined.getByText("Từ chối", { exact: true })).toBeVisible()

  // The member reads both outcomes, then the approved perk's page credits them.
  const memberPage = await member.newPage()
  await memberPage.goto("/perks?view=submissions")
  const mine = memberPage.getByTestId("my-perk-submissions")
  await expect(
    mine
      .getByRole("listitem")
      .filter({ hasText: names[1] })
      .getByText("Lý do: Ưu đãi này chỉ dành cho khách ở nước ngoài."),
  ).toBeVisible()
  await expect(mine.getByRole("listitem").filter({ hasText: names[0] }).getByText("Đã duyệt")).toBeVisible()
  await view(memberPage, info, "submissions-decided")

  await mine.getByRole("link", { name: names[0] }).click()
  await expect(memberPage.getByRole("heading", { name: names[0] })).toBeVisible()
  await expect(memberPage.getByTestId("perk-credit")).toHaveText("Đề xuất bởi Ngô Minh Châu")
  await expect(memberPage.getByText("Sắp có").first()).toBeVisible()
  await view(memberPage, info, "perk-credit")
  await member.close()

  // Once the approved perk is deleted, its submission no longer offers to edit it.
  await page.getByRole("tab", { name: "Perk", exact: true }).click()
  await page.getByRole("row").filter({ hasText: names[0] }).getByRole("button", { name: "Xoá" }).click()
  await page.getByRole("alertdialog").getByRole("button", { name: "Xoá" }).click()
  await expect(page.getByText("Đã xoá perk")).toBeVisible()
  await page.getByRole("tab", { name: /Đề xuất chờ duyệt/ }).click()
  await expect(approved.getByText("Đã duyệt")).toBeVisible()
  await approved.scrollIntoViewIfNeeded()
  await view(page, info, "admin-approved-deleted")
  await expect(approved.getByRole("button", { name: "Sửa perk" })).toHaveCount(0)
})
