import { readFileSync } from "node:fs";
import { expect, test, type Page } from "@playwright/test";

// Keep fault injection isolated from the shared listener queue, but use real media events.
async function openQueue(page: Page, names: string[], failure?: number) {
  const audio =
    "data:audio/wav;base64," +
    readFileSync("../.local/sample/orbit.wav").toString("base64");
  const songs = names.map((name) => ({
    id: name.repeat(32),
    name,
    artist: "Demo",
    album: "Demo",
    durationMs: 24000,
    cover: "data:,",
  }));
  let queue = {
    ids: songs.map((s) => s.id),
    current: 0,
    mode: "sequence",
    version: 1,
  };
  const writes: (typeof queue)[] = [];
  await page.addInitScript(() => {
    const Original = window.Audio;
    window.Audio = class extends Original {
      constructor() {
        super();
        Object.assign(window, { sample: this });
      }
    };
  });
  await page.route("**/api/v1/**", (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    const send = (json: unknown) => route.fulfill({ json });
    if (path.endsWith("/me"))
      return send({
        role: "listener",
        name: "test",
        csrf: "test",
        readOnly: false,
      });
    if (path.endsWith("/me/library"))
      return send({
        artists: [],
        favorites: [],
        playlists: [],
        hot: [],
        topArtists: [],
      });
    if (path.endsWith("/search")) return send(songs);
    if (path.endsWith("/playback-grants"))
      return send({ url: audio, lyrics: "", expiresIn: 300 });
    if (path.endsWith("/me/queue")) {
      if (req.method() === "PUT") {
        const next = req.postDataJSON();
        writes.push(next);
        if (failure && writes.length === 1)
          return route.fulfill({
            status: failure,
            json: { code: failure === 409 ? "conflict" : "temporary" },
          });
        queue = { ...next, version: queue.version + 1 };
      }
      return send(queue);
    }
    return route.fulfill({ status: 204 });
  });
  await page.goto("http://127.0.0.1:5173/queue");
  await page.getByRole("button", { name: "Play", exact: true }).click();
  await page.waitForFunction(() => window.sample.currentTime > 0);
  return writes;
}
test("unlike a queued track outside the first hundred favorites", async ({
  page,
}) => {
  await openQueue(page, ["a"]);
  const song = {
    id: "a".repeat(32),
    name: "Older",
    artist: "Demo",
    album: "Demo",
    cover: "data:,",
    durationMs: 24000,
    liked: true,
  };
  const favorites = Array.from({ length: 100 }, (_, n) =>
    n.toString(16).padStart(32, "0"),
  );
  await page.route("**/me/library", (r) =>
    r.fulfill({
      json: { favorites, artists: [], playlists: [], topArtists: [], hot: [] },
    }),
  );
  await page.route("**/api/v1/search*", (r) => r.fulfill({ json: [song] }));
  await page.route("**/me/favorites/song/" + song.id, (r) => {
    song.liked = r.request().method() !== "DELETE";
    return r.fulfill({ status: 204 });
  });
  await page.reload();
  await page
    .getByRole("button", { name: "Unlike", exact: true })
    .click({ timeout: 5000 });
  const like = page.getByRole("button", { name: "Like", exact: true });
  await expect(like).toBeEnabled();
  expect(song.liked).toBe(false);
  await page.reload();
  await expect(like).toBeEnabled();
});
for (const removed of [0, 1]) {
  test(`removing duplicate at position ${removed} while paused`, async ({
    page,
  }) => {
    let grants = 0;
    page.on("request", (r) => {
      if (r.url().endsWith("/playback-grants")) grants++;
    });
    await openQueue(page, ["a", "a"]);
    await page.getByRole("button", { name: "Pause", exact: true }).click();
    await page.evaluate(() => {
      window.sample.currentTime = 15;
    });
    await page
      .getByRole("button", { name: "Remove", exact: true })
      .nth(removed)
      .click();
    await expect(page.locator(".track")).toHaveCount(1);
    expect(await page.evaluate(() => window.sample.paused)).toBe(true);
    await page.getByRole("button", { name: "Play", exact: true }).click();
    await page.waitForFunction(
      () => !window.sample.paused && window.sample.currentTime > 0,
    );
    const time = await page.evaluate(() => window.sample.currentTime);
    if (removed === 0) expect(time).toBeLessThan(3);
    else expect(time).toBeGreaterThanOrEqual(15);
    expect(grants).toBe(removed === 0 ? 2 : 1);
  });
}
declare global {
  interface Window {
    sample: HTMLAudioElement;
  }
}
for (const status of [503, 409]) {
  test(`natural completion after mode write returns ${status}`, async ({
    page,
  }) => {
    const writes = await openQueue(page, ["a", "b"], status);
    await page.locator("footer .mode").click();
    await expect(page.getByRole("alert")).toContainText(
      status === 409 ? "Queue changed" : "Could not save queue",
    );
    await page.evaluate(
      () =>
        new Promise<void>((resolve) => {
          const audio = window.sample;
          audio.addEventListener("ended", () => resolve(), { once: true });
          audio.currentTime = audio.duration - 0.3;
        }),
    );
    if (status === 409) {
      await expect(
        page.getByRole("button", { name: "Play", exact: true }),
      ).toBeVisible();
      await page.evaluate(
        () =>
          new Promise<void>((resolve) =>
            requestAnimationFrame(() => requestAnimationFrame(() => resolve())),
          ),
      );
      expect(writes).toHaveLength(1);
    } else {
      await expect(page.locator("footer .current b")).toHaveText("b");
      expect(writes[1]).toMatchObject({
        mode: "sequence",
        current: 1,
        version: 1,
      });
    }
  });
}
