import { test, expect, type Page } from "@playwright/test";

async function login(page: Page, account: string) {
  await page.goto("http://127.0.0.1:5173/community");
  await page.getByLabel("Account").fill(account);
  await page
    .getByLabel("Password")
    .fill(process.env[account.toUpperCase() + "_PASSWORD"]!);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("status")).toHaveText("Connected");
}
async function configure(page: Page, alias: string, open: boolean) {
  await page.getByRole("button", { name: "Profile", exact: true }).click();
  await page.getByLabel("Display name").fill(alias);
  await page.getByLabel("Public profile").setChecked(open);
  if (open) await page.getByLabel("Allow direct messages").check();
  const saved = page.waitForResponse(
    (r) => r.url().endsWith("/me/profile") && r.status() === 204,
  );
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await saved;
}

test("two listeners reconnect, recall and clear only their side", async ({
  page,
  browser,
}) => {
  const other = await browser.newPage();
  let interrupt: () => Promise<void>;
  let offline = false;
  await other.routeWebSocket("**/me/events", async (ws) => {
    if (offline) {
      await ws.close();
      return;
    }
    const server = ws.connectToServer();
    interrupt = async () => {
      await Promise.all([ws.close(), server.close()]);
    };
  });
  const a = "North" + Date.now();
  const b = "South" + Date.now();
  await page.goto("http://127.0.0.1:5173/");
  await page.getByRole("button", { name: "Register" }).click();
  await expect(page.getByLabel("Verification code")).toBeVisible();
  await expect
    .poll(() =>
      page
        .locator("button img")
        .evaluate((img) => (img as HTMLImageElement).naturalWidth),
    )
    .toBe(72);
  await login(page, "listener");
  await login(other, "second");
  try {
    await page
      .locator("input[type=file]")
      .setInputFiles("../.local/sample/orbit.png");
    await expect
      .poll(() =>
        page
          .locator("img.portrait")
          .evaluate((img) => (img as HTMLImageElement).naturalWidth),
      )
      .toBe(256);
    await page.setViewportSize({ width: 360, height: 820 });
    await configure(page, a, true);
    await expect
      .poll(() => page.evaluate(() => document.documentElement.scrollWidth))
      .toBeLessThanOrEqual(360);
    await configure(other, b, true);
    for (const [site, alias] of [
      [page, b],
      [other, a],
    ] as const) {
      await site.reload();
      await expect(site.getByRole("status")).toHaveText("Connected");
      await site.getByRole("button", { name: /^Messages/ }).click();
      await site.getByRole("button", { name: new RegExp(alias) }).click();
    }
    const send = async (text: string) => {
      await page.getByLabel("Message", { exact: true }).fill(text);
      await page.getByRole("button", { name: "Send", exact: true }).click();
      await expect(page.getByText(text, { exact: true })).toBeVisible();
    };
    await page
      .getByLabel("Shared picture")
      .setInputFiles("../.local/sample/orbit.png");
    await page.getByRole("button", { name: "Send", exact: true }).click();
    const picture = other.getByRole("img", { name: "Shared picture" }).last();
    await expect
      .poll(() => picture.evaluate((i) => (i as HTMLImageElement).naturalWidth))
      .toBeGreaterThan(0);
    const url = await picture.getAttribute("src");
    await page
      .locator(".bubble.mine")
      .filter({ has: page.locator("img") })
      .last()
      .getByRole("button", { name: "Recall" })
      .click();
    await expect
      .poll(() =>
        other.evaluate(async (url) => (await fetch(url!)).status, url),
      )
      .toBe(404);
    await send(a + " live");
    await expect
      .poll(() => page.evaluate(() => document.documentElement.scrollWidth))
      .toBeLessThanOrEqual(360);
    await expect(other.getByText(a + " live", { exact: true })).toBeVisible();
    // Break the socket without resetting the page or its last acknowledged revision.
    offline = true;
    await interrupt!();
    await expect(other.getByRole("status")).toHaveText("Reconnecting");
    await page
      .getByText(a + " live", { exact: true })
      .locator("..")
      .getByRole("button", { name: "Recall" })
      .click();
    await expect(page.getByText(a + " live", { exact: true })).toHaveCount(0);
    await send(a + " offline");
    const catchUp = other.waitForResponse(
      (r) =>
        r.url().includes("/me/changes?after=") &&
        Number(new URL(r.url()).searchParams.get("after")) > 0 &&
        r.ok(),
    );
    offline = false;
    await expect(other.getByRole("status")).toHaveText("Connected");
    await catchUp;
    await expect(
      other.getByText(a + " offline", { exact: true }),
    ).toBeVisible();
    await expect(other.getByText(a + " live", { exact: true })).toHaveCount(0);
    await other.getByRole("button", { name: "Mark read" }).click();
    await expect(
      page.getByText(a + " offline", { exact: true }).locator(".."),
    ).toContainText("Read");
    other.once("dialog", (d) => d.accept());
    await other.getByRole("button", { name: "Clear history" }).click();
    await expect(other.getByText("No messages")).toBeVisible();
    await expect(page.getByText(a + " offline", { exact: true })).toBeVisible();
  } finally {
    offline = false;
    for (const site of [page, other]) {
      await site.goto("http://127.0.0.1:5173/community");
      await configure(site, "", false);
    }
    await other.close();
  }
});
