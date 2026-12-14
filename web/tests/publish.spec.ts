import { test, expect, type Page } from "@playwright/test";

async function signIn(page: Page, studio = false) {
  await page.goto(studio ? "http://localhost:5174" : "http://127.0.0.1:5173");
  await page
    .getByLabel("Password")
    .fill(process.env[studio ? "ADMIN_PASSWORD" : "LISTENER_PASSWORD"]!);
  await page.getByRole("button", { name: "Sign in" }).click();
}

test("session lookup failure offers retry instead of requesting credentials", async ({
  page,
}) => {
  await page.route(
    "**/api/v1/me",
    (route) => route.fulfill({ status: 502, body: "" }),
    { times: 1 },
  );
  await page.goto("http://127.0.0.1:5173");
  await expect(page.getByRole("alert")).toContainText("Load failed");
  await expect(page.getByLabel("Password")).toHaveCount(0);
  await page.getByRole("button", { name: "Reload" }).click();
  await expect(page.getByLabel("Password")).toBeVisible();
});

test("publish, search, play across navigation and restore a paused queue", async ({
  page,
  context,
}, testInfo) => {
  const title = "Orbit " + Date.now().toString().slice(-7);
  const shot = (p: Page, name: string) =>
    p.screenshot({
      animations: "disabled",
      path: testInfo.outputPath(`${name}.png`),
    });
  await signIn(page, true);
  await page
    .getByRole("textbox", { name: "Add artist" })
    .fill("Neon Atlas " + title);
  await page.getByRole("button", { name: "Add artist" }).click();
  await page
    .getByRole("textbox", { name: "Add album" })
    .fill("After the Solstice");
  await page.getByRole("button", { name: "Add album" }).click();
  await page.getByLabel("Track title").fill(title);
  for (const [field, ext] of [
    ["audio", "wav"],
    ["cover", "png"],
    ["lyrics", "lrc"],
  ])
    await page
      .locator(`input[name=${field}]`)
      .setInputFiles(`../.local/sample/orbit.${ext}`);
  await page
    .locator("input[name=video]")
    .setInputFiles("../server/internal/modules/media/testdata/orbit.mp4");
  await page.getByLabel("Allow audio downloads").check();
  const create = page.getByRole("button", { name: "Create draft" });
  for (const width of [1440, 1024, 768, 390, 360]) {
    await page.setViewportSize({ width, height: 820 });
    await create.scrollIntoViewIfNeeded();
    await expect(create).toBeInViewport();
    await expect
      .poll(() =>
        page.evaluate(() => {
          const controls = document.querySelectorAll(
            "aside input, aside select, aside button",
          );
          return (
            document.documentElement.scrollWidth <= innerWidth &&
            Array.from(controls).every((el) => {
              const box = el.getBoundingClientRect();
              return box.left >= 0 && box.right <= innerWidth;
            })
          );
        }),
      )
      .toBe(true);
    await page
      .locator("aside")
      .screenshot({ path: testInfo.outputPath(`form-${width}.png`) });
  }
  await shot(page, "publish");
  await page.route("**/api/v1/uploads", (route) =>
    route.fulfill({ status: 503 }),
  );
  await create.click();
  await expect(page.locator(".files [role=alert]")).toBeVisible();
  await page.unroute("**/api/v1/uploads");
  await expect(page.getByLabel("Track title")).toHaveValue(title);
  for (const field of ["audio", "cover", "lyrics", "video"]) {
    await expect(page.locator(`input[name=${field}]`)).not.toHaveValue("");
  }
  await expect(page.getByLabel("Allow audio downloads")).toBeChecked();
  await create.click();
  await expect(page.locator(".files button")).toBeDisabled();
  await expect(page.getByLabel("Track title")).toBeDisabled();
  const row = page.locator("article").filter({ hasText: title });
  await row.getByRole("button", { name: "Preview" }).click();
  await expect
    .poll(() =>
      page
        .locator("audio")
        .evaluate((el) => (el as HTMLAudioElement).currentTime),
    )
    .toBeGreaterThan(0);
  await page
    .locator("audio")
    .evaluate((el) => (el as HTMLAudioElement).pause());
  await shot(page, "studio");
  await row.getByRole("button", { name: "Publish" }).click();
  await expect(row).toContainText("Published");
  await page.setViewportSize({ width: 1440, height: 820 });
  await page.getByRole("button", { name: "Operations" }).click();
  await expect(page.locator(".metrics article")).toHaveCount(6);
  await page.getByRole("button", { name: "Tracks", exact: true }).click();
  await expect(
    page.locator(".records article").filter({ hasText: title }),
  ).toContainText("published");
  await page.getByRole("button", { name: "Audit", exact: true }).click();
  await expect(page.locator(".records")).toContainText("publish");
  await shot(page, "operations");
  await page.getByRole("button", { name: "Videos", exact: true }).click();
  const videoRow = page.locator(".records article").filter({ hasText: title });
  page.once("dialog", (d) => d.accept());
  await videoRow.getByRole("button", { name: "Hide video" }).click();
  await expect(videoRow).toContainText("Hidden");
  const listener = await context.newPage();
  await signIn(listener);
  await expect(
    listener.locator(".track").filter({ hasText: title }),
  ).toBeVisible();
  const videoVisible = () =>
    listener.evaluate(async (q) => {
      const r = await fetch("/api/v1/search?q=" + encodeURIComponent(q));
      return (await r.json())[0]?.video;
    }, title);
  await expect.poll(videoVisible).toBe(false);
  page.once("dialog", (d) => d.accept());
  await videoRow.getByRole("button", { name: "Show video" }).click();
  await expect.poll(videoVisible).toBe(true);
  await shot(listener, "home");
  // An active editorial slot may feature an older release on the home page.
  await listener.locator('a[href="/playlists/latest"]').click();
  await listener.locator('a[href^="/artists/"]').first().click();
  await expect(listener.locator(".collection h1")).toContainText("Neon Atlas");
  await listener.getByRole("button", { name: "Follow", exact: true }).click();
  await listener.getByRole("button", { name: "Unfollow", exact: true }).click();
  await listener.locator('a[href^="/albums/"]').first().click();
  await expect(listener.locator(".collection h1")).toContainText(
    "After the Solstice",
  );
  await listener.locator('nav a[href="/"]').click();
  await listener.locator('a[href="/playlists/latest"]').click();
  await expect(
    listener.getByRole("button", { name: "Play all" }),
  ).toBeVisible();
  await shot(listener, "collection");
  const search = listener.getByRole("searchbox");
  await search.fill(title);
  await search.press("Enter");
  await expect(listener).toHaveURL(/search/);
  await listener.getByRole("button", { name: "Track", exact: true }).click();
  await listener.locator(".track").filter({ hasText: title }).click();
  const position = () =>
    listener
      .locator("footer input[type=range]")
      .first()
      .evaluate((el) => Number((el as HTMLInputElement).value));
  await expect.poll(position).toBeGreaterThan(0);
  const before = await position();
  await listener.locator('nav a[href="/queue"]').click();
  await expect(listener).toHaveURL(/queue/);
  await expect.poll(position).toBeGreaterThan(before);
  await listener.getByRole("button", { name: "Pause", exact: true }).click();
  const pausedAt = await position();
  // Advance browser time only; this must trigger a new grant without restarting the song.
  await listener.clock.setFixedTime(new Date(Date.now() + 16 * 60 * 1000));
  const renewal = listener.waitForResponse(
    (r) => r.url().endsWith("/playback-grants") && r.status() === 200,
  );
  await listener.getByRole("button", { name: "Play", exact: true }).click();
  await renewal;
  await expect.poll(position).toBeGreaterThan(pausedAt);
  await listener.getByRole("button", { name: "Now playing" }).click();
  const dialog = listener.getByRole("dialog");
  const active = dialog.locator('.lyrics [aria-current="true"]');
  await dialog.getByRole("button", { name: "Pause", exact: true }).click();
  await dialog.getByRole("button", { name: "Final movement" }).click();
  await expect(active).toHaveText("Final movement");
  await expect.poll(position).toBeCloseTo(16, 0);
  await dialog.getByRole("button", { name: "Orbit", exact: true }).click();
  await expect(active).toHaveText("Orbit");
  await expect.poll(position).toBe(0);
  const download = listener.waitForEvent("download");
  await dialog.getByRole("button", { name: "Download" }).click();
  expect((await download).suggestedFilename()).toBe("track.wav");
  if (
    await listener.evaluate(() =>
      document
        .createElement("video")
        .canPlayType('video/mp4; codecs="avc1.42E01E, mp4a.40.2"'),
    )
  ) {
    await dialog.getByRole("button", { name: "Play", exact: true }).click();
    await dialog.getByRole("button", { name: "Music video" }).click();
    await expect
      .poll(() =>
        dialog
          .locator("video")
          .evaluate((v) => (v as HTMLVideoElement).currentTime),
      )
      .toBeGreaterThan(0);
    await expect(
      dialog.getByRole("button", { name: "Play", exact: true }),
    ).toBeVisible();
    await dialog.getByRole("button", { name: "Close video" }).click();
  }
  await shot(listener, "player");
  await listener.keyboard.press("Escape");
  const mode = listener.locator("footer .mode");
  // Repeated local runs may start in any saved mode.
  for (
    let i = 0;
    i < 2 &&
    (await mode.getAttribute("aria-label")) !== "Playback mode: Repeat all";
    i++
  ) {
    await mode.click();
    await expect(mode).toBeEnabled();
  }
  await expect(mode).toHaveAccessibleName("Playback mode: Repeat all");
  await listener.route(
    "**/api/v1/me/queue",
    (route) => route.fulfill({ status: 409, json: { code: "conflict" } }),
    { times: 1 },
  );
  await mode.click();
  await expect(listener.getByRole("alert")).toContainText("Queue changed");
  await expect(mode).toHaveAccessibleName("Playback mode: Repeat all");
  await mode.click();
  await expect(mode).toHaveAccessibleName("Playback mode: Repeat one");
  const replay = listener.waitForResponse(
    (r) => r.url().endsWith("/playback-grants") && r.ok(),
  );
  await listener.getByRole("slider", { name: "Seek" }).fill("23.5");
  await listener.getByRole("button", { name: "Play", exact: true }).click();
  await replay;
  await expect.poll(position).toBeLessThan(5);
  await listener.getByRole("button", { name: "Pause", exact: true }).click();
  await listener.reload();
  await expect(listener.locator("footer")).toContainText(title);
  await expect(
    listener.getByRole("button", { name: "Play", exact: true }),
  ).toBeVisible();
  await expect(mode).toHaveAccessibleName("Playback mode: Repeat one");
  await mode.click();
  await expect(mode).toHaveAccessibleName("Playback mode: Shuffle");
  await listener.getByRole("button", { name: "Language" }).click();
  await expect(mode).toHaveAccessibleName("播放模式: 随机播放");
  await mode.click();
  await expect(mode).toHaveAccessibleName("播放模式: 列表循环");
  await listener.getByRole("button", { name: "Language" }).click();
  for (const width of [360, 390, 768, 1024, 1440]) {
    await listener.setViewportSize({ width, height: 820 });
    await expect
      .poll(() => listener.evaluate(() => document.documentElement.scrollWidth))
      .toBeLessThanOrEqual(width);
    if (width === 390) await shot(listener, "mobile");
  }
  await listener.setViewportSize({ width: 1440, height: 820 });
  await listener.getByRole("button", { name: "Like", exact: true }).click();
  await expect(
    listener.getByRole("button", { name: "Unlike", exact: true }),
  ).toBeVisible();
  await listener.locator('nav a[href="/library"]').click();
  await listener.getByLabel("New playlist").fill(title);
  await listener.getByRole("button", { name: "Create", exact: true }).click();
  const liked = listener.locator(".song-line").filter({ hasText: title });
  await liked.getByRole("button", { name: "Add to playlist" }).click();
  await listener
    .getByRole("button", { name: title + " · 1 · Private" })
    .click();
  await expect(liked.getByRole("button", { name: "Remove" })).toBeVisible();
  await shot(listener, "library");
  await listener.setViewportSize({ width: 360, height: 820 });
  await listener.getByRole("button", { name: "Theme" }).click();
  await listener.getByRole("button", { name: "Language" }).click();
  await expect(listener.locator("footer")).toContainText(title);
  await expect
    .poll(() => listener.evaluate(() => document.documentElement.scrollWidth))
    .toBeLessThanOrEqual(360);
  await expect(listener.getByText(/今日收听.*分钟/)).toBeVisible();
  await shot(listener, "library-mobile-zh");
  await listener.getByRole("button", { name: "Language" }).click();
  await listener.setViewportSize({ width: 1440, height: 820 });
  listener.once("dialog", (d) => d.accept());
  await listener.getByRole("button", { name: "Delete playlist" }).click();
  await expect(
    listener.getByRole("button", { name: "Delete playlist" }),
  ).toHaveCount(0);
  await liked.getByRole("button", { name: "Unlike" }).click();
  await expect(liked).toHaveCount(0);
  await listener.locator('nav a[href="/queue"]').click();
  // Simulate one unavailable older song without changing the persisted queue.
  await listener.route(
    "**/api/v1/me/queue",
    async (route) => {
      const response = await route.fetch();
      const queue = await response.json();
      queue.ids.push("0".repeat(32));
      await route.fulfill({ response, json: queue });
    },
    { times: 1 },
  );
  await listener.reload();
  await expect(listener.getByRole("alert")).toContainText("Load failed");
  await expect(listener.locator("footer")).toContainText(title);
  await expect(
    listener.getByRole("button", { name: "Next", exact: true }),
  ).toBeDisabled();
  await expect(
    listener.locator(".track").filter({ hasText: title }),
  ).toBeDisabled();
});
