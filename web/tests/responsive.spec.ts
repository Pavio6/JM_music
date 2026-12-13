import { test, expect, type Page } from "@playwright/test";

async function fit(page: Page) {
  await expect
    .poll(() =>
      page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      ),
    )
    .toBeLessThanOrEqual(0);
}

test("read-only Studio reports fit mobile and tablet in both themes", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 360, height: 820 });
  await page.goto("http://localhost:5174");
  await page.getByLabel("Account").fill("auditor");
  await page.getByLabel("Password").fill(process.env.AUDITOR_PASSWORD!);
  await page.getByRole("button", { name: "Sign in" }).click();
  const panel = page.locator("main.operations");
  await expect(panel).toContainText("Read only");
  for (const width of [360, 768]) {
    await page.setViewportSize({ width, height: 820 });
    for (const name of [
      "Overview",
      "Tracks",
      "Listeners",
      "Categories",
      "Feedback",
      "Daily plays",
      "Audit",
    ]) {
      await panel.getByRole("button", { name, exact: true }).first().click();
      await expect(panel.locator(".metrics,.records")).toHaveCount(1);
      await expect(panel.locator("article button, input,form")).toHaveCount(0);
      await fit(page);
    }
    await page.getByRole("button", { name: "Theme" }).click();
  }
  await page.getByRole("button", { name: "Language" }).click();
  await expect(panel).toContainText("只读");
  await fit(page);
  await page.screenshot({ path: info.outputPath("audit-zh.png") });
});
