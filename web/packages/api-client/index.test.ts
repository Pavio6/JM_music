import { describe, expect, it } from "vitest";
import { unwrap } from "./index";

describe("API boundary", () => {
  it("preserves empty lists and successful responses without bodies", async () => {
    await expect(unwrap(Promise.resolve({ data: [] }))).resolves.toEqual([]);
    await expect(unwrap(Promise.resolve({}))).resolves.toBeUndefined();
  });
  it("surfaces a stale snapshot rather than treating it as a successful save", async () => {
    await expect(
      unwrap(Promise.resolve({ error: { code: "conflict" } })),
    ).rejects.toThrow("conflict");
  });
});
