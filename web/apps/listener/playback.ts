import type { Queue } from "@jm/api-client";

export type Step = "previous" | "next" | "ended";

export function advance(queue: Queue, history: number[], action: Step) {
  const { ids, current, mode } = queue;
  const size = ids.length;
  if (!size) return;
  if (mode === "single" && action === "ended") return { current, history };
  if (mode === "shuffle" && size > 1) {
    // Positions, not song IDs, distinguish repeated entries in the same queue.
    if (action === "previous") {
      const previous = history.at(-1);
      if (previous === undefined) return;
      return { current: previous, history: history.slice(0, -1) };
    }
    const jump = 1 + Math.floor(Math.random() * (size - 1));
    return {
      current: (current + jump) % size,
      history: [...history.slice(-99), current],
    };
  }
  const direction = action === "previous" ? -1 : 1;
  return { current: (current + direction + size) % size, history: [] };
}

type Cue = { ms: number; text: string };

export function parseLyrics(source: string): Cue[] {
  // Positive LRC offsets bring the words forward relative to the recording.
  const offset = Number(
    source.match(/^[ \t\uFEFF]*\[offset:([+-]?\d{1,8})\]/im)?.[1] ?? 0,
  );
  const cues: Cue[] = [];
  let expanded = 0;
  for (const line of source.split(/\r?\n/)) {
    const times: number[] = [];
    const text = line
      .trim()
      .replace(
        /\[(\d{1,4}):([0-5]\d)(?:[.:](\d{1,3}))?\]/g,
        (_, minutes, seconds, fraction = "") => {
          times.push(
            Number(minutes) * 60000 +
              Number(seconds) * 1000 +
              Number(fraction.padEnd(3, "0")) -
              offset,
          );
          return "";
        },
      )
      .trim();
    // Repeated tags can amplify a small file into a very large DOM. Fall back to plain text.
    expanded += text.length * times.length;
    if (expanded > 524288 || cues.length + times.length > 4096) return [];
    for (const ms of times) cues.push({ ms, text });
  }
  return cues.sort((a, b) => a.ms - b.ms);
}

export function activeCue(cues: Cue[], ms: number) {
  let low = 0;
  let high = cues.length;
  while (low < high) {
    const mid = (low + high) >>> 1;
    if (cues[mid].ms <= ms) low = mid + 1;
    else high = mid;
  }
  return low - 1;
}
