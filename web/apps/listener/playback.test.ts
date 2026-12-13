import { describe, expect, it } from "vitest";
import type { Queue } from "@jm/api-client";
import { activeCue, advance, parseLyrics } from "./playback";

describe("timed lyrics", () => {
  it("orders multiple tags, applies global offsets and keeps timed pauses", () => {
    const cues = parseLyrics(
      "[ar:JM]\n[00:08.1][00:01.25]Chorus\r\n[00:04.015]\n[offset:+250]",
    );
    expect(cues).toEqual([
      { ms: 1000, text: "Chorus" },
      { ms: 3765, text: "" },
      { ms: 7850, text: "Chorus" },
    ]);
    expect(
      [0, 1000, 3765, 9000, 1200].map((ms) => activeCue(cues, ms)),
    ).toEqual([-1, 0, 1, 2, 0]);
    expect(parseLyrics("[offset:-500]\n[01:00]Later")[0].ms).toBe(60500);
  });
  it("falls back to text for unsynced, invalid or excessively expanded files", () => {
    expect(parseLyrics("A plain line\n[00:72]invalid")).toEqual([]);
    expect(parseLyrics("[00:01]".repeat(1000) + "a".repeat(1000))).toEqual([]);
  });
});

describe("queue transitions", () => {
  const queue: Queue = {
    ids: ["a", "b", "a"],
    current: 2,
    mode: "sequence",
    version: 1,
  };
  it("wraps both ways and repeats one only on natural end", () => {
    expect(advance(queue, [], "ended")?.current).toBe(0);
    expect(advance({ ...queue, current: 0 }, [], "previous")?.current).toBe(2);
    const single = { ...queue, mode: "single" as const };
    expect(advance(single, [], "ended")?.current).toBe(2);
    expect(advance(single, [], "next")?.current).toBe(0);
    expect(advance(single, [], "previous")?.current).toBe(1);
  });
  it("uses actual shuffle history even for duplicate songs", () => {
    const shuffled = { ...queue, mode: "shuffle" as const };
    const next = advance(shuffled, [0], "ended")!;
    expect([0, 1]).toContain(next.current);
    expect(
      advance({ ...shuffled, current: next.current }, next.history, "previous"),
    ).toEqual({ current: 2, history: [0] });
    expect(advance(shuffled, [], "previous")).toBeUndefined();
  });
  it("handles empty and single-item queues without a random retry loop", () => {
    expect(
      advance({ ...queue, ids: [], current: 0 }, [], "next"),
    ).toBeUndefined();
    expect(
      advance(
        { ...queue, ids: ["a"], current: 0, mode: "shuffle" },
        [],
        "ended",
      )?.current,
    ).toBe(0);
  });
});
