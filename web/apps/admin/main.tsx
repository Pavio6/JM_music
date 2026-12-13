import { useState } from "react";
import { createRoot } from "react-dom/client";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import { ArrowUpRight, Disc3, Plus, RefreshCw } from "lucide-react";
import { Access, Brand, time, Tools } from "@jm/ui";
import { api, unwrap, grant, upload } from "@jm/api-client";
import { Operations } from "./Operations";
import "./studio.css";

function Studio({
  logout,
  readOnly,
}: {
  logout: () => void;
  readOnly: boolean;
}) {
  const [operations, setOperations] = useState(readOnly);
  const { t } = useTranslation();
  const [artist, setArtist] = useState("");
  const [album, setAlbum] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [preview, setPreview] = useState<{
    name: string;
    src: string;
    video?: boolean;
  }>();
  const artists = useQuery({
    queryKey: ["artists"],
    queryFn: () => unwrap(api.GET("/admin/artists")),
  });
  const albums = useQuery({
    queryKey: ["albums", artist],
    enabled: !!artist,
    queryFn: () =>
      unwrap(api.GET("/admin/albums", { params: { query: { artist } } })),
  });
  const songs = useQuery({
    queryKey: ["studio"],
    queryFn: () => unwrap(api.GET("/admin/songs")),
  });
  async function run(fn: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(
        e instanceof Error && e.message.startsWith("Invalid ")
          ? t(e.message)
          : t("Save failed. Check the fields and try again."),
      );
    } finally {
      setBusy(false);
    }
  }
  function credits(kind: "Artist" | "Album") {
    const isArtist = kind === "Artist";
    const disabled = busy || (!isArtist && !artist);
    return (
      <section className="credit">
        <label>
          {t(kind)}
          <select
            disabled={disabled}
            value={isArtist ? artist : album}
            onChange={(e) => {
              if (isArtist) {
                setArtist(e.target.value);
                setAlbum("");
              } else setAlbum(e.target.value);
            }}
          >
            <option value="">{t("Choose")}</option>
            {(isArtist ? artists : albums).data?.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name}
              </option>
            ))}
          </select>
        </label>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const form = e.currentTarget;
            const name = String(new FormData(form).get("name")).trim();
            void run(async () => {
              if (isArtist) {
                const row = await unwrap(
                  api.POST("/admin/artists", { body: { name } }),
                );
                await artists.refetch();
                setArtist(row.id);
                setAlbum("");
              } else {
                const row = await unwrap(
                  api.POST("/admin/albums", {
                    body: { name, artistId: artist },
                  }),
                );
                await albums.refetch();
                setAlbum(row.id);
              }
              form.reset();
            });
          }}
        >
          <input
            aria-label={t(isArtist ? "Add artist" : "Add album")}
            placeholder={t(isArtist ? "Add artist" : "Add album")}
            required
            name="name"
            maxLength={120}
            disabled={disabled}
          />
          <button
            aria-label={t(isArtist ? "Add artist" : "Add album")}
            disabled={disabled}
          >
            <Plus />
          </button>
        </form>
      </section>
    );
  }
  return (
    <>
      <header>
        <Brand studio />
        {!readOnly && (
          <button
            onClick={() => {
              setPreview(undefined);
              setOperations(!operations);
            }}
            disabled={busy}
          >
            {t(operations ? "Catalog" : "Operations")}
          </button>
        )}
        <Tools logout={logout} />
      </header>
      {operations || readOnly ? (
        <Operations readOnly={readOnly} />
      ) : (
        <main className="studio">
          <section>
            <div className="title">
              <h1>{t("Catalog")}</h1>
              <button
                aria-label={t("Refresh")}
                onClick={() => void songs.refetch()}
              >
                <RefreshCw />
              </button>
            </div>
            {(songs.error || artists.error || albums.error) && (
              <p role="alert">{t("Load failed")}</p>
            )}
            {preview && (
              <div className="preview">
                <strong>{preview.name}</strong>
                {preview.video ? (
                  <video
                    controls
                    autoPlay
                    playsInline
                    src={preview.src}
                    onError={() => setError(t("Playback failed. Try again."))}
                  />
                ) : (
                  <audio
                    controls
                    autoPlay
                    src={preview.src}
                    onError={() => setError(t("Playback failed. Try again."))}
                  />
                )}
              </div>
            )}
            {songs.isLoading ? (
              <p>…</p>
            ) : songs.data?.length === 0 ? (
              <div className="empty">
                <Disc3 />
                <h2>{t("No releases yet")}</h2>
              </div>
            ) : (
              songs.data?.map((song) => (
                <article key={song.id}>
                  <img src={song.cover} alt="" />
                  <div className="min-w-0 flex-1">
                    <b>{song.name}</b>
                    <small>
                      {song.artist} · {song.album} ·{" "}
                      {time(song.durationMs / 1000)}
                    </small>
                  </div>
                  <small className={song.status}>
                    {t(
                      song.status === "retired"
                        ? "retired"
                        : song.status === "draft"
                          ? "Draft"
                          : "Published",
                    )}
                  </small>
                  <button
                    disabled={busy}
                    onClick={() =>
                      void run(async () => {
                        const g = await grant(song.id);
                        setPreview({ name: song.name, src: g.url });
                      })
                    }
                  >
                    {t("Preview")}
                  </button>
                  {song.video && (
                    <button
                      disabled={busy}
                      onClick={() =>
                        void run(async () => {
                          const g = await unwrap(
                            api.POST("/songs/{id}/video-grants", {
                              params: { path: { id: song.id } },
                            }),
                          );
                          setPreview({
                            name: song.name,
                            src: g.url,
                            video: true,
                          });
                        })
                      }
                    >
                      MV
                    </button>
                  )}
                  {song.status === "draft" && (
                    <button
                      className="primary"
                      disabled={busy}
                      onClick={() =>
                        void run(async () => {
                          await unwrap(
                            api.POST("/admin/songs/{id}/publish", {
                              params: { path: { id: song.id } },
                            }),
                          );
                          await songs.refetch();
                        })
                      }
                    >
                      {t("Publish")}
                      <ArrowUpRight />
                    </button>
                  )}
                </article>
              ))
            )}
          </section>
          <aside>
            <h2>{t("New track")}</h2>
            {credits("Artist")}
            {credits("Album")}
            <form
              className="files"
              onSubmit={(e) => {
                e.preventDefault();
                const form = e.currentTarget;
                const f = new FormData(form);
                void run(async () => {
                  const lrc = f.get("lyrics") as File;
                  const mv = f.get("video") as File;
                  const [audio, cover, lyrics, video] = await Promise.all([
                    upload(f.get("audio") as File, "audio"),
                    upload(f.get("cover") as File, "cover"),
                    lrc.size ? upload(lrc, "lyrics") : undefined,
                    mv.size ? upload(mv, "video") : undefined,
                  ]);
                  await unwrap(
                    api.POST("/admin/songs", {
                      body: {
                        albumId: album,
                        name: String(f.get("name")).trim(),
                        cover,
                        audio,
                        lyrics,
                        video,
                        downloadable: f.has("downloadable"),
                      },
                    }),
                  );
                  form.reset();
                  await songs.refetch();
                });
              }}
            >
              <label>
                {t("Track title")}
                <input disabled={busy} name="name" required maxLength={120} />
              </label>
              <label>
                {t("Audio")} · MP3 / PCM WAV · 32 MiB
                <input
                  disabled={busy}
                  name="audio"
                  required
                  type="file"
                  accept=".mp3,.wav"
                />
              </label>
              <label>
                {t("Cover")} · JPG / PNG · 5 MiB
                <input
                  disabled={busy}
                  required
                  type="file"
                  name="cover"
                  accept="image/jpeg,image/png"
                />
              </label>
              <label>
                {t("Lyrics")} · LRC / TXT · 256 KiB
                <input
                  disabled={busy}
                  type="file"
                  name="lyrics"
                  accept=".lrc,.txt"
                />
              </label>
              {error && <p role="alert">{error}</p>}
              <label>
                {t("Music video")} · H.264 MP4 · 64 MiB
                <input
                  name="video"
                  type="file"
                  accept="video/mp4"
                  disabled={busy}
                />
              </label>
              <label>
                <input name="downloadable" type="checkbox" disabled={busy} />
                {t("Allow audio downloads")}
              </label>
              <button className="primary" disabled={busy || !album}>
                {t(busy ? "Verifying files…" : "Create draft")}
              </button>
            </form>
          </aside>
        </main>
      )}
    </>
  );
}
createRoot(document.getElementById("root")!).render(
  <Access studio>
    {(logout, user) => <Studio logout={logout} readOnly={user.readOnly} />}
  </Access>,
);
