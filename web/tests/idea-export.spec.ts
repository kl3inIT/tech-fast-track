import { expect, test } from "@playwright/test"
import { readFile } from "node:fs/promises"

import { grantAdmin } from "./fasttrack.ts"
import { signInAdminByApi, signInByApi, uniqueEmail } from "./support.ts"

// "Xuất Excel" on the admin ideas list downloads every visible idea as XLSX, and "Tải CSV" as CSV, where an anonymous
// idea's author is "Ẩn danh", never the account behind it, and a named one's is its name and team (issue #69).
test("an admin downloads the ideas as Excel and CSV", async ({ page, playwright }, info) => {
  const tok = `${info.project.name === "phone" ? "P" : "D"}${Date.now().toString(36)}`
  const member = await playwright.request.newContext({ baseURL: info.project.use.baseURL })
  await signInByApi(member, uniqueEmail(info, "export.author"))
  const title = `Ý tưởng để xuất Excel ${tok}`
  const res = await member.post("/api/ideas", {
    data: {
      title,
      description: "Gom các ý tưởng ra một file để gửi cho nhóm.",
      anonymous: true,
      needs: [{ kind: "data", text: "Danh sách ý tưởng" }],
    },
  })
  expect(res.status(), await res.text()).toBe(201)
  const profile = await member.put("/api/accounts/me", { data: { displayName: "Lê Hà", team: "Nhóm Vận hành" } })
  expect(profile.ok(), await profile.text()).toBe(true)
  const namedTitle = `Ý tưởng có tên để xuất ${tok}`
  const named = await member.post("/api/ideas", {
    data: { title: namedTitle, description: "Ý tưởng đăng bằng tên thật.", anonymous: false },
  })
  expect(named.status(), await named.text()).toBe(201)
  await member.dispose()

  const email = `e2e.export.admin.${info.project.name}.${Date.now().toString(36)}@example.com`
  grantAdmin(email)
  await signInAdminByApi(page.request, email)
  await page.goto("/admin/ideas")
  const excel = page.getByRole("link", { name: "Xuất Excel", exact: true })
  await expect(excel).toBeVisible()
  await expect(page.getByRole("link", { name: "Tải CSV", exact: true })).toBeVisible()
  await expect(page.getByRole("table")).toBeVisible()
  await page.screenshot({
    path: `test-results/screens/${info.project.name}-admin-ideas-export.png`,
    animations: "disabled",
  })

  const [xlsx] = await Promise.all([page.waitForEvent("download"), excel.click()])
  expect(xlsx.suggestedFilename()).toMatch(/^y-tuong-\d{8}-\d{4}\.xlsx$/)
  await xlsx.saveAs(`test-results/exports/${info.project.name}-${xlsx.suggestedFilename()}`)

  const [csv] = await Promise.all([
    page.waitForEvent("download"),
    page.getByRole("link", { name: "Tải CSV", exact: true }).click(),
  ])
  expect(csv.suggestedFilename()).toMatch(/^y-tuong-\d{8}-\d{4}\.csv$/)
  const text = await readFile(await csv.path(), "utf8")
  expect(text.split("\n")[0]).toBe(
    "\ufeffSTT,Tiêu đề,Mô tả,Cần gì để làm,Người đăng,Upvote,Bình luận,Muốn tham gia,Trạng thái,Ngày đăng,Link",
  )
  const row = text.split("\n").find((line) => line.includes(title))
  expect(row).toContain("Dữ liệu: Danh sách ý tưởng")
  expect(row).toContain(",Ẩn danh,")
  expect(row).not.toContain("Lê Hà")
  expect(text.split("\n").find((line) => line.includes(namedTitle))).toContain(",Lê Hà (Nhóm Vận hành),")
})
