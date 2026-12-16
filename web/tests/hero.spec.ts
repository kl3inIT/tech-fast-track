import { expect, test } from "@playwright/test"

// Reduced motion shows each number as it is, without the count-up.
test.use({ reducedMotion: "reduce" })

test("the hero's third number counts the people who posted an idea", async ({ page }, info) => {
  await page.goto("/")
  const numbers = page.getByTestId("headline-numbers")
  await expect(numbers).toContainText("người tham gia")

  // Other specs post ideas at the same time, so read the API and the page again until they agree.
  await expect(async () => {
    const res = await page.request.get("/api/ideas/stats")
    expect(res.ok()).toBe(true)
    const stats = (await res.json()) as { participants?: number }
    await page.reload()
    const third = numbers.locator("div").filter({ hasText: "người tham gia" }).locator("dd")
    await expect(third).not.toBeEmpty()
    expect(stats.participants).toBeGreaterThan(0)
    expect(await third.innerText()).toBe(stats.participants?.toLocaleString("vi-VN"))
  }).toPass({ timeout: 15_000 })

  await page.screenshot({ path: `test-results/screens/${info.project.name}-hero.png`, animations: "disabled" })
})
