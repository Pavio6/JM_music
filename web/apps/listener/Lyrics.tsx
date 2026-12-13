import { useEffect, useMemo, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { activeCue, parseLyrics } from "./playback";

export function Lyrics({
  audio,
  text,
}: {
  audio: HTMLAudioElement;
  text: string | null | undefined;
}) {
  const { t } = useTranslation();
  const cues = useMemo(() => parseLyrics(text ?? ""), [text]);
  const [active, setActive] = useState(-1);
  const panel = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const update = () =>
      setActive(activeCue(cues, Math.round(audio.currentTime * 1000)));
    update();
    audio.addEventListener("timeupdate", update);
    audio.addEventListener("seeked", update);
    return () => {
      audio.removeEventListener("timeupdate", update);
      audio.removeEventListener("seeked", update);
    };
  }, [audio, cues]);
  useEffect(() => {
    const box = panel.current;
    if (!box) return;
    // Scroll only the lyric pane, not the surrounding mobile player.
    const line = box.querySelector<HTMLElement>("[aria-current]");
    box.scrollTop = line
      ? line.offsetTop - (box.clientHeight - line.offsetHeight) / 2
      : 0;
  }, [active, cues]);
  return (
    <div className="lyrics" aria-label={t("Lyrics")} role="region" ref={panel}>
      {text === undefined ? (
        "…"
      ) : text === null ? (
        t("Lyrics unavailable")
      ) : !cues.length ? (
        <pre>{text.trim() || t("No lyrics")}</pre>
      ) : (
        cues.map(({ ms, text }, i) =>
          text ? (
            <button
              key={i}
              aria-current={ms === cues[active]?.ms ? "true" : undefined}
              onClick={() => {
                audio.currentTime = Math.max(0, ms / 1000);
              }}
            >
              {text}
            </button>
          ) : (
            <br key={i} />
          ),
        )
      )}
    </div>
  );
}
