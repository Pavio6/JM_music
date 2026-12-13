import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { NavLink } from "react-router";
import { useTranslation } from "react-i18next";
import { ArrowDown, ArrowUp, Heart, Plus, Trash2 } from "lucide-react";
import { api, unwrap, type Song } from "@jm/api-client";

const id = () => crypto.randomUUID().replaceAll("-", "");
const snapshot = () => unwrap(api.GET("/me/library"));
type Data = Awaited<ReturnType<typeof snapshot>>;
type List = Data["playlists"][number];
const views = {
  favorites: "Liked songs",
  recent: "Recently played",
  top: "Most played",
  hot: "Hot 50",
  rising: "Rising 50",
  releases: "New 50",
} as const;

export function recordStart(kind: "video" | "playlist", target: string) {
  const event = id();
  // A retry must reuse the event key even when the first response was lost.
  const send = () =>
    unwrap(
      api.PUT("/me/starts/{id}", {
        params: { path: { id: event } },
        body: { kind, target },
      }),
    );
  void send()
    .catch(send)
    .catch(() => undefined);
}
export function useListening(audio: HTMLAudioElement) {
  const client = useQueryClient();
  const session = useRef<
    { song: string; event: string; elapsed: number; sent: number } | undefined
  >(undefined);
  useEffect(() => {
    let last = audio.currentTime;
    function report() {
      const p = session.current;
      const delta = audio.currentTime - last;
      last = audio.currentTime;
      if (!p || !Number.isFinite(audio.duration)) return;
      // Seeking must not count skipped time. Keep the same event on grant renewal.
      if (!audio.seeking && delta > 0 && delta < 2) p.elapsed += delta * 1000;
      const elapsedMs = Math.floor(Math.min(p.elapsed, audio.duration * 1000));
      if (
        elapsedMs <= p.sent ||
        (!audio.paused && !audio.ended && elapsedMs - p.sent < 10000)
      )
        return;
      p.sent = elapsedMs;
      void unwrap(
        api.PUT("/me/listens/{id}", {
          params: { path: { id: p.event } },
          body: { song: p.song, elapsedMs },
        }),
      )
        .then(() =>
          client.invalidateQueries({
            queryKey: ["library"],
            refetchType: "none",
          }),
        )
        .catch(() => {
          if (p.sent === elapsedMs) p.sent = 0;
        });
    }
    function reset() {
      last = audio.currentTime;
    }
    const events = ["timeupdate", "pause", "ended"];
    for (const event of events) audio.addEventListener(event, report);
    audio.addEventListener("seeking", reset);
    audio.addEventListener("loadedmetadata", reset);
    return () => {
      for (const event of events) audio.removeEventListener(event, report);
      audio.removeEventListener("seeking", reset);
      audio.removeEventListener("loadedmetadata", reset);
    };
  }, [audio, client]);
  return (song: string, renewed: boolean) => {
    if (!renewed || session.current?.song !== song)
      session.current = { song, event: id(), elapsed: 0, sent: 0 };
  };
}

export function useLibrary() {
  const client = useQueryClient();
  const data = useQuery({ queryKey: ["library"], queryFn: snapshot });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function write(action: () => Promise<unknown>) {
    if (busy) return false;
    setBusy(true);
    setError("");
    try {
      await action();
      await data.refetch({ throwOnError: true });
      return true;
    } catch (e) {
      setError(
        e instanceof Error && e.message === "conflict"
          ? "Library changed. Refresh first."
          : "Save failed. Check the fields and try again.",
      );
      return false;
    } finally {
      setBusy(false);
    }
  }
  // Membership belongs to the displayed item, not the latest hundred favorites.
  function favorite(
    kind: "playlist" | "song" | "artist",
    id: string,
    liked: boolean,
  ) {
    const params = { path: { kind, id } };
    return write(async () => {
      if (liked)
        await unwrap(api.DELETE("/me/favorites/{kind}/{id}", { params }));
      else await unwrap(api.PUT("/me/favorites/{kind}/{id}", { params }));
      if (kind !== "playlist")
        await client.invalidateQueries({ queryKey: ["catalog"] });
    });
  }
  function save(p: List) {
    return write(() =>
      unwrap(
        api.PUT("/me/playlists/{id}", {
          params: { path: { id: p.id } },
          body: {
            name: p.name,
            public: p.public,
            version: p.version,
            ids: p.ids,
          },
        }),
      ),
    );
  }
  function remove(p: List) {
    return write(() =>
      unwrap(
        api.DELETE("/me/playlists/{id}", {
          params: { path: { id: p.id }, query: { version: p.version } },
        }),
      ),
    );
  }
  return {
    data,
    busy,
    error,
    favorite,
    save,
    remove,
    refresh: () => {
      setError("");
      void data.refetch();
    },
  };
}
type Library = ReturnType<typeof useLibrary>;

export function Like({ library, song }: { library: Library; song: Song }) {
  const { t } = useTranslation();
  const liked = song.liked;
  return (
    <button
      aria-pressed={!!liked}
      aria-label={t(liked ? "Unlike" : "Like")}
      disabled={library.busy || !library.data.data}
      onClick={() => void library.favorite("song", song.id, liked)}
    >
      <Heart fill={liked ? "currentColor" : "none"} />
    </button>
  );
}

export function LibraryPanel({
  library,
  play,
  disabled,
}: {
  library: Library;
  play: (songs: Song[], index: number, playlist?: string) => void;
  disabled: boolean;
}) {
  const { t, i18n } = useTranslation();
  const [tab, setTab] = useState(
    () => new URLSearchParams(location.search).get("playlist") || "favorites",
  );
  const [target, setTarget] = useState("");
  const { data, busy, save, remove, favorite } = library;
  const refresh = data.refetch;
  useEffect(() => {
    void refresh();
  }, [refresh]);
  const lists = data.data?.playlists ?? [];
  const mine = lists.filter((p) => p.mine);
  const selected = lists.find((p) => p.id === tab);
  const dest = mine.find((p) => p.id === target) ?? mine[0];
  const ids =
    selected?.ids ??
    (Object.hasOwn(views, tab)
      ? data.data?.[tab as keyof typeof views]
      : undefined) ??
    [];
  const songs = useQuery({
    queryKey: ["catalog", "library-tracks", ids],
    enabled: ids.length > 0,
    queryFn: () =>
      unwrap(api.GET("/search", { params: { query: { ids: ids.join(",") } } })),
  });
  const byID = new Map(songs.data?.map((s) => [s.id, s]));
  const rows = ids.map((i) => byID.get(i)).filter((s): s is Song => !!s);
  const liked = selected?.liked;
  function move(i: number, j: number) {
    if (!selected || rows.length !== ids.length) return;
    const order = [...ids];
    const [entry] = order.splice(i, 1);
    if (j >= 0) order.splice(j, 0, entry);
    void save({ ...selected, ids: order });
  }
  if (!data.data) return <p>{t(data.error ? "Load failed" : "…")}</p>;
  return (
    <section className="shelf">
      <div className="heading">
        <h1>{t("Library")}</h1>
        <button onClick={library.refresh}>{t("Refresh")}</button>
      </div>
      <small>
        {t("Today (UTC)")} · {Math.floor(data.data.todayMs / 60000)} {t("min")}{" "}
        · {t("Updated")}{" "}
        {new Date(data.data.asOf).toLocaleTimeString(i18n.language)}
      </small>
      <div className="tabs">
        {data.data.topArtists.length > 0 && (
          <details>
            <summary>{t("Top artists")}</summary>
            {data.data.topArtists.map((a, i) => (
              <NavLink
                key={a.id}
                className="credit-link"
                to={"/artists/" + a.id}
              >
                {i + 1} · {a.name}
              </NavLink>
            ))}
          </details>
        )}
        {data.data.artists.map((a) => (
          <NavLink className="credit-link" key={a.id} to={"/artists/" + a.id}>
            {a.name}
          </NavLink>
        ))}
        {Object.entries(views).map(([key, label]) => (
          <button
            key={key}
            aria-pressed={tab === key}
            onClick={() => setTab(key)}
          >
            {t(label)}
          </button>
        ))}
      </div>
      <form
        className="bar"
        onSubmit={async (e) => {
          e.preventDefault();
          const form = e.currentTarget;
          const name = String(new FormData(form).get("name")).trim();
          const key = id();
          if (
            await save({
              id: key,
              version: 0,
              name,
              public: false,
              mine: true,
              liked: false,
              ids: [],
            })
          ) {
            form.reset();
            setTarget(key);
          }
        }}
      >
        <input
          name="name"
          maxLength={120}
          required
          disabled={busy}
          aria-label={t("New playlist")}
          placeholder={t("New playlist")}
        />
        <button className="primary" disabled={busy}>
          <Plus />
          {t("Create")}
        </button>
      </form>
      <div className="tabs">
        {lists.map((p) => (
          <button
            key={p.id}
            aria-pressed={tab === p.id}
            onClick={() => setTab(p.id)}
          >
            {p.liked ? "♥ " : ""}
            {p.name} · {p.ids.length} · {t(p.public ? "Public" : "Private")}
          </button>
        ))}
      </div>
      {selected?.mine && (
        <form
          className="bar"
          key={selected.id + selected.version}
          onSubmit={(e) => {
            e.preventDefault();
            const fields = new FormData(e.currentTarget);
            void save({
              ...selected,
              name: String(fields.get("name")).trim(),
              public: fields.has("shared"),
            });
          }}
        >
          <input
            aria-label={t("Rename")}
            name="name"
            defaultValue={selected.name}
            maxLength={120}
            required
          />
          <label>
            <input
              type="checkbox"
              name="shared"
              defaultChecked={selected.public}
            />
            {t("Public")}
          </label>
          <button disabled={busy}>{t("Save")}</button>
          <button
            type="button"
            disabled={busy}
            aria-label={t("Delete playlist")}
            onClick={async () => {
              if (confirm(t("Delete playlist?")) && (await remove(selected)))
                setTab("favorites");
            }}
          >
            <Trash2 />
          </button>
        </form>
      )}
      <div className="bar">
        <h2>
          {selected?.name ??
            t(
              Object.hasOwn(views, tab)
                ? views[tab as keyof typeof views]
                : "Playlist",
            )}
        </h2>
        {selected && (
          <button
            aria-label={t(liked ? "Unlike" : "Like")}
            disabled={busy}
            onClick={() =>
              void favorite("playlist", selected.id, selected.liked)
            }
          >
            <Heart fill={liked ? "currentColor" : "none"} />
          </button>
        )}
        {rows.length > 0 && (
          <button
            className="primary"
            disabled={disabled}
            onClick={() => play(rows, 0, selected?.id)}
          >
            {t("Play all")}
          </button>
        )}
        {mine.length > 0 && !selected?.mine && (
          <select
            aria-label={t("Add to playlist")}
            value={dest.id}
            onChange={(e) => setTarget(e.target.value)}
          >
            {mine.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        )}
      </div>
      {songs.isError || (!songs.isLoading && rows.length !== ids.length) ? (
        <p role="alert">{t("Load failed")}</p>
      ) : songs.isLoading ? (
        <div className="skeleton" />
      ) : !rows.length ? (
        <p className="empty">{t("No tracks yet")}</p>
      ) : (
        rows.map((song, i) => (
          <div key={i} className="song-line">
            <button
              disabled={disabled}
              className="mini-song"
              onClick={() => play(rows, i, selected?.id)}
            >
              <img alt="" src={song.cover} />
              <span>
                {song.name}
                <small>{song.artist}</small>
              </span>
            </button>
            <Like song={song} library={library} />
            {selected?.mine ? (
              <>
                <button
                  aria-label={t("Move up")}
                  disabled={busy || rows.length !== ids.length || i === 0}
                  onClick={() => move(i, i - 1)}
                >
                  <ArrowUp />
                </button>
                <button
                  aria-label={t("Move down")}
                  disabled={
                    busy || rows.length !== ids.length || i === rows.length - 1
                  }
                  onClick={() => move(i, i + 1)}
                >
                  <ArrowDown />
                </button>
                <button
                  aria-label={t("Remove")}
                  disabled={busy || rows.length !== ids.length}
                  onClick={() => move(i, -1)}
                >
                  <Trash2 />
                </button>
              </>
            ) : (
              dest && (
                <button
                  aria-label={t("Add to playlist")}
                  disabled={
                    busy || dest.ids.length >= 100 || dest.ids.includes(song.id)
                  }
                  onClick={() =>
                    void save({ ...dest, ids: [...dest.ids, song.id] })
                  }
                >
                  <Plus />
                </button>
              )
            )}
          </div>
        ))
      )}
    </section>
  );
}
