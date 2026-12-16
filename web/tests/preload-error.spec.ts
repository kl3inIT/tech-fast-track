import { expect, test } from "@playwright/test"

import { shot } from "./support.ts"

const homeHeading = "Có ý tưởng công nghệ? Đưa nó đi nhanh hơn."

test("reloads once on vite:preloadError when a lazy route chunk 404s and renders the page", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()

  let reloads = 0
  let preloadErrorPrevented = false
  page.on("load", () => {
    reloads += 1
  })
  await page.exposeFunction("__recordPreloadError", (prevented: boolean) => {
    preloadErrorPrevented = prevented
  })
  await page.evaluate(() => {
    const win = globalThis as unknown as {
      addEventListener: (type: string, fn: (event: { defaultPrevented: boolean }) => void) => void
      __recordPreloadError: (prevented: boolean) => void
    }
    win.addEventListener("vite:preloadError", (event) => {
      win.__recordPreloadError(event.defaultPrevented)
    })
  })

  // Simulate a deploy removing old hashed chunks: the lazy chunk 404s until the page reloads.
  await page.route("**/assets/challenges.index-*.js", async (route) => {
    if (reloads === 0) {
      await route.fulfill({ status: 404, contentType: "text/plain", body: "Not Found" })
      return
    }
    await route.continue()
  })

  await page.getByRole("link", { name: "Xem tất cả" }).click()

  await expect.poll(() => reloads).toBe(1)
  expect(preloadErrorPrevented).toBe(true)
  if (new URL(page.url()).pathname === "/challenges") {
    await expect(page.getByRole("heading", { name: "Đề bài", exact: true })).toBeVisible()
  } else {
    await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()
    await page.getByRole("link", { name: "Xem tất cả" }).click()
    await expect(page.getByRole("heading", { name: "Đề bài", exact: true })).toBeVisible()
  }
  expect(reloads).toBe(1)
  await expect
    .poll(() => page.evaluate(() => globalThis.sessionStorage.getItem("fasttrack:vite-preload-error-reloaded")))
    .toBeNull()
  await shot(page, info, "preload-error-reloaded")
})

test("does not loop when a lazy route chunk keeps returning 404", async ({ page }, info) => {
  await page.goto("/")
  await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()

  let reloads = 0
  page.on("load", () => {
    reloads += 1
  })
  let missingChunkRequests = 0
  await page.route("**/assets/challenges.index-*.js", async (route) => {
    missingChunkRequests += 1
    await route.fulfill({ status: 404, contentType: "text/plain", body: "Not Found" })
  })

  await page.getByRole("link", { name: "Xem tất cả" }).click()
  await expect.poll(() => reloads).toBe(1)

  // Trigger a second failure while the guard is set: if the reload returned to /, navigate again.
  const requestsAfterReload = missingChunkRequests
  if (new URL(page.url()).pathname !== "/challenges") {
    await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()
    await page.getByRole("link", { name: "Xem tất cả" }).click()
    await expect.poll(() => missingChunkRequests).toBeGreaterThan(requestsAfterReload)
  }

  await expect(
    page.getByText(/Something went wrong|Failed to fetch dynamically imported module/i).first(),
  ).toBeVisible()
  await page.waitForTimeout(500)
  expect(reloads).toBe(1)
  await shot(page, info, "preload-error-stopped")
})

test("does not loop when a lazy route chunk returns a slow 404 after reload", async ({ page }) => {
  await page.goto("/")
  await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()

  let reloads = 0
  page.on("load", () => {
    reloads += 1
  })
  let missingChunkRequests = 0
  await page.route("**/assets/challenges.index-*.js", async (route) => {
    missingChunkRequests += 1
    const delayMs = reloads === 0 ? 300 : 10_500
    await new Promise((resolve) => setTimeout(resolve, delayMs))
    await route.fulfill({ status: 404, contentType: "text/plain", body: "Not Found" })
  })

  await page.getByRole("link", { name: "Xem tất cả" }).click()
  await expect.poll(() => reloads).toBe(1)

  const requestsAfterReload = missingChunkRequests
  if (new URL(page.url()).pathname !== "/challenges") {
    await expect(page.getByRole("heading", { name: homeHeading })).toBeVisible()
    await page.getByRole("link", { name: "Xem tất cả" }).click()
    await expect.poll(() => missingChunkRequests).toBeGreaterThan(requestsAfterReload)
  }

  await expect(page.getByText(/Something went wrong|Failed to fetch dynamically imported module/i).first()).toBeVisible(
    { timeout: 15_000 },
  )
  await page.waitForTimeout(500)
  expect(reloads).toBe(1)
})

test("does not reload on hover preload 404 and reloads once when clicked", async ({ page }) => {
  await page.goto("/")
  const heading = page.getByRole("heading", { name: homeHeading })
  await expect(heading).toBeVisible()

  let reloads = 0
  page.on("load", () => {
    reloads += 1
  })
  let missingChunkRequests = 0
  await page.route("**/assets/challenges.index-*.js", async (route) => {
    missingChunkRequests += 1
    await route.fulfill({ status: 404, contentType: "text/plain", body: "Not Found" })
  })

  const link = page.getByRole("link", { name: "Xem tất cả" })

  await link.hover()
  await expect.poll(() => missingChunkRequests).toBeGreaterThanOrEqual(1)
  await page.waitForTimeout(300)

  await expect(heading).toBeVisible()
  await heading.hover()
  await link.hover()
  await page.waitForTimeout(300)
  expect(reloads).toBe(0)

  await link.click()
  await expect.poll(() => reloads).toBe(1)
  await expect(
    page.getByText(/Something went wrong|Failed to fetch dynamically imported module/i).first(),
  ).toBeVisible()
  await page.waitForTimeout(500)
  expect(reloads).toBe(1)
})
