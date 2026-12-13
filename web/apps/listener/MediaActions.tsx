import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { api, unwrap, type Song } from "@jm/api-client";

import { recordStart } from "./Library";
export function MediaActions({
  song,
  audio,
}: {
  song: Song;
  audio: HTMLAudioElement;
}) {
  const { t } = useTranslation();
  const [url, setUrl] = useState("");
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);
  const counted = useRef(false);
  const player = useRef<HTMLVideoElement>(null);
  const [lifetime] = useState(() => new AbortController());
  useEffect(() => {
    const stop = () => player.current?.pause();
    audio.addEventListener("play", stop);
    return () => {
      lifetime.abort();
      audio.removeEventListener("play", stop);
    };
  }, [audio, lifetime]);
  async function request(download: boolean) {
    setBusy(true);
    setError(false);
    try {
      const params = { path: { id: song.id } };
      const signal = lifetime.signal;
      const result = await unwrap(
        api.POST(
          download ? "/songs/{id}/download-grants" : "/songs/{id}/video-grants",
          { params, signal },
        ),
      );
      if (signal.aborted) return;
      if (download) {
        const link = document.createElement("a");
        link.href = result.url;
        link.rel = "noreferrer";
        link.download = "";
        link.click();
      } else {
        audio.pause();
        counted.current = false;
        setUrl(result.url);
      }
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  }
  if (!song.video && !song.downloadable) return null;
  return (
    <div className="media-actions">
      {song.downloadable && (
        <button disabled={busy} onClick={() => void request(true)}>
          {t("Download")}
        </button>
      )}
      {song.video && (
        <button
          disabled={busy}
          onClick={() => (url ? setUrl("") : void request(false))}
        >
          {t(url ? "Close video" : "Music video")}
        </button>
      )}
      {url && (
        <video
          ref={player}
          controls
          playsInline
          autoPlay
          src={url}
          onPlay={() => audio.pause()}
          onPlaying={() => {
            if (!counted.current) {
              counted.current = true;
              recordStart("video", song.id);
            }
          }}
          onError={() => {
            setError(true);
            setUrl("");
          }}
        />
      )}
      {error && <p role="alert">{t("Media unavailable")}</p>}
    </div>
  );
}
