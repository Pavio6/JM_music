"""Generate original, deterministic demo assets without downloading music or artwork."""

import struct
import wave
import zlib
from math import exp, hypot, pi, sin
from pathlib import Path

out = Path(__file__).resolve().parents[1] / ".local" / "sample"
out.mkdir(parents=True, exist_ok=True)
rate = 22050
notes = [220, 329.63, 440, 554.37, 293.66, 440, 554.37, 659.25]
with wave.open(str(out / "orbit.wav"), "wb") as wav:
    wav.setparams((1, 2, rate, 0, "NONE", ""))
    samples = bytearray()
    for i in range(24 * rate):
        t = i / rate
        beat = int(t * 2)
        phase = t % 0.5
        lead = sin(2 * pi * notes[beat % 8] * phase) * exp(-6 * phase)
        bass = sin(2 * pi * notes[beat % 8 // 4 * 4] / 2 * phase)
        samples.extend(
            struct.pack(
                "<h",
                int(
                    (lead * 14000 + bass * 3600)
                    * min(1, phase * 80, (0.5 - phase) * 70)
                ),
            )
        )
    wav.writeframes(samples)
(out / "orbit.lrc").write_text(
    "[00:00.00]Orbit\n[00:08.00]An original JM Music instrumental\n[00:16.00]Final movement\n"
)


def chunk(name, data):
    return (
        struct.pack(">I", len(data))
        + name
        + data
        + struct.pack(">I", zlib.crc32(name + data))
    )


pixels = bytearray()
for y in range(512):
    pixels.append(0)
    for x in range(512):
        r = hypot(x - 268, y - 218)
        arc = sin(0.14 * r + 4 * sin(y * 0.013))
        if r < 118:
            color = (255, int(231 - r * 0.9), 98)
        elif y > 290 + 50 * sin(0.008 * x):
            color = (31, int(62 + arc * 25), int(105 + arc * 39))
        else:
            color = (int(119 + 126 * y / 512), int(79 + arc * 16), int(190 + 44 * arc))
        pixels.extend(color)
header = struct.pack(">IIBBBBB", 512, 512, 8, 2, 0, 0, 0)
(out / "orbit.png").write_bytes(
    b"\x89PNG\r\n\x1a\n"
    + chunk(b"IHDR", header)
    + chunk(b"IDAT", zlib.compress(pixels))
    + chunk(b"IEND", b"")
)
assert (out / "orbit.wav").stat().st_size == 44 + 24 * rate * 2
