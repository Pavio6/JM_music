import { useEffect, useEffectEvent, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, NavLink, useLocation, useNavigate } from "react-router";
import { useTranslation } from "react-i18next";
import { useQuery } from "@tanstack/react-query";
import * as Dialog from "@radix-ui/react-dialog";
import {
  ArrowUpRight,
  AudioLines,
  Compass,
  Disc3,
  ListMusic,
  Library,
  Users,
  ListPlus,
  Trash2,
  Pause,
  Play,
  Repeat,
  Repeat1,
  Shuffle,
  Search,
  SkipBack,
  SkipForward,
  Volume2,
  X,
} from "lucide-react";
import { api, unwrap, grant, type Queue, type Song } from "@jm/api-client";
import { Access, Brand, time, Tools } from "@jm/ui";
import { Community } from "./Community";
import {
  LibraryPanel,
  Like,
  useLibrary,
  useListening,
  recordStart,
} from "./Library";
import { Lyrics } from "./Lyrics";
import { MediaActions } from "./MediaActions";
import { advance, type Step } from "./playback";
import "./listener.css";

const modes = {
  sequence: { icon: Repeat, label: "Repeat all", next: "single" },
  single: { icon: Repeat1, label: "Repeat one", next: "shuffle" },
  shuffle: { icon: Shuffle, label: "Shuffle", next: "sequence" },
} as const;

function Progress({ audio }: { audio: HTMLAudioElement }) {
  const { t } = useTranslation();
  const [position, setPosition] = useState(() => audio.currentTime);
  useEffect(() => {
    const tick = () => setPosition(audio.currentTime);
    audio.addEventListener("timeupdate", tick);
    return () => audio.removeEventListener("timeupdate", tick);
  }, [audio]);
  return (
    <div className="progress">
      <small>{time(position)}</small>
      <input
        aria-label={t("Seek")}
        type="range"
        min={0}
        max={audio.duration || 1}
        value={position}
        step="0.1"
        onChange={(e) => {
          audio.currentTime = e.target.valueAsNumber;
        }}
      />
      <small>{time(audio.duration)}</small>
    </div>
  );
}

function Listen({ logout }: { logout: () => void }) {
  const { t } = useTranslation();
  const loc = useLocation();
  const navigate = useNavigate();
  const personal = useLibrary();
  const shelf = loc.pathname === "/library";
  const queued = loc.pathname === "/queue";
  const artist = loc.pathname.match(/^\/artists\/([a-f0-9]{32})$/)?.[1];
  const album = loc.pathname.match(/^\/albums\/([a-f0-9]{32})$/)?.[1];
  const collection =
    !!artist || !!album || loc.pathname === "/playlists/latest";
  const query = new URLSearchParams(loc.search).get("q") || "";
  const fields = {
    all: "All tracks",
    track: "Track",
    artist: "Artist",
    album: "Album",
    video: "Music video",
  } as const;
  const [field, setField] = useState<keyof typeof fields>("all");
  const filtered = !!artist || !!album || !!query;
  const [audio] = useState(() => new Audio());
  const listen = useListening(audio);
  const [playing, setPlaying] = useState(false);
  const [message, setMessage] = useState("");
  const [lyrics, setLyrics] = useState<string | null | undefined>("");
  const [history, setHistory] = useState<number[]>([]);
  const [ended, setEnded] = useState(false);
  const [queueConflict, setQueueConflict] = useState(false);
  const [saved, setSaved] = useState<Queue>();
  const [pending, setPending] = useState(false);
  const version = useRef(0);
  const [lifetime] = useState(() => new AbortController());
  const source = useRef("");
  const expires = useRef(0);
  const search = useRef<HTMLInputElement>(null);
  const library = useQuery({
    queryKey: ["catalog"],
    queryFn: () => unwrap(api.GET("/search")),
  });
  const results = useQuery({
    queryKey: ["catalog", "search", query, field, artist, album],
    enabled: filtered,
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/search", {
          params: {
            query: { q: query, artist, album, field: query ? field : "all" },
          },
          signal,
        }),
      ),
  });
  const initial = useQuery({
    queryKey: ["queue"],
    refetchOnWindowFocus: false,
    queryFn: () => unwrap(api.GET("/me/queue")),
  });
  const queue = saved ?? initial.data;
  const tracks = library.data ?? [];
  const [category, setCategory] = useState("");
  const shared =
    personal.data.data?.playlists.filter((p) => p.public && p.ids.length) ?? [];
  const covers = Array.from(new Set(shared.map((p) => p.ids[0])));
  const shelfSongs = useQuery({
    queryKey: ["shelf", covers],
    enabled: loc.pathname === "/" && covers.length > 0,
    queryFn: () =>
      unwrap(
        api.GET("/search", { params: { query: { ids: covers.join(",") } } }),
      ),
  });
  const trending = useQuery({
    queryKey: ["trending", personal.data.data?.hot],
    enabled: loc.pathname === "/" && !!personal.data.data?.hot.length,
    queryFn: () =>
      unwrap(
        api.GET("/search", {
          params: { query: { ids: personal.data.data!.hot.join(",") } },
        }),
      ),
  });
  const hotArtists = new Map(
    (personal.data.data?.hot ?? []).flatMap((id) => {
      const s = trending.data?.find((row) => row.id === id);
      return s ? [[s.artistId, s.artist] as const] : [];
    }),
  );
  // Queue metadata must survive navigation and reflect withdrawals independently of the home feed.
  const recent = new Set(tracks.map((s) => s.id));
  const ids = [...new Set(queue?.ids)].join(",");
  const restored = useQuery({
    queryKey: ["catalog", "queue-tracks", ids],
    enabled: !!ids,
    queryFn: ({ signal }) =>
      unwrap(api.GET("/search", { params: { query: { ids } }, signal })),
  });
  const byID = new Map(
    (restored.data ?? [...tracks, ...(results.data ?? [])]).map((s) => [
      s.id,
      s,
    ]),
  );
  // Never write a partially hydrated queue back as if the missing songs were removed.
  const entries =
    queue?.ids
      .map((id) => byID.get(id))
      .filter((song): song is Song => !!song) ?? [];
  const incomplete = entries.length !== queue?.ids.length;
  const list = queued ? entries : filtered ? (results.data ?? []) : tracks;
  const current = queue ? byID.get(queue.ids[queue.current]) : undefined;
  useEffect(() => {
    const started = () => setPlaying(true);
    const stopped = () => setPlaying(false);
    function focus(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key === "k") {
        e.preventDefault();
        search.current?.focus();
      }
    }
    window.addEventListener("keydown", focus);
    audio.addEventListener("playing", started);
    audio.addEventListener("pause", stopped);
    audio.preload = "metadata";
    return () => {
      lifetime.abort();
      window.removeEventListener("keydown", focus);
      audio.removeEventListener("playing", started);
      audio.removeEventListener("pause", stopped);
      audio.onerror = null;
      audio.pause();
      audio.removeAttribute("src");
      audio.load();
    };
  }, [audio, lifetime]);
  async function play(
    id: string,
    resumeAt = 0,
    renewed = false,
    playlist?: string,
  ) {
    const request = ++version.current;
    setMessage("");
    audio.pause();
    setEnded(false);
    setLyrics(undefined);
    try {
      const res = await grant(id);
      // A previous selection can finish signing after the user has skipped ahead.
      if (lifetime.signal.aborted || request !== version.current) return;
      listen(id, renewed);
      source.current = id;
      expires.current = Date.now() + res.expiresIn * 1000;
      // A seek can issue a new Range request after the original grant expired.
      audio.onerror = () => {
        if (lifetime.signal.aborted || request !== version.current) return;
        if (!renewed && Date.now() >= expires.current) {
          void play(id, audio.currentTime, true);
        } else setMessage("Playback failed. Try again.");
      };
      audio.src = res.url;
      if (resumeAt > 0) audio.currentTime = resumeAt;
      if (res.lyrics)
        void fetch(res.lyrics, { signal: lifetime.signal })
          .then((r) => (r.ok ? r.text() : null))
          .then((text) => {
            if (version.current === request) setLyrics(text);
          })
          .catch(() => {
            if (version.current === request) setLyrics(null);
          });
      else setLyrics("");
      await audio.play();
      if (playlist && request === version.current)
        recordStart("playlist", playlist);
    } catch {
      if (request === version.current) {
        setLyrics((value) => value ?? null);
        setMessage("Playback failed. Try again.");
      }
    }
  }
  async function save(
    body: Queue,
    positions: number[],
    action: "play" | "keep" | "reset" = "play",
    playlist?: string,
  ) {
    if (pending) return;
    setPending(true);
    setMessage("");
    try {
      const next = await unwrap(api.PUT("/me/queue", { body }));
      if (lifetime.signal.aborted) return;
      // Commit shuffle history only after the versioned queue write succeeds.
      setQueueConflict(false);
      setSaved(next);
      setHistory(positions);
      if (
        !next.ids.length ||
        action === "reset" ||
        (action === "keep" &&
          source.current &&
          source.current !== next.ids[next.current])
      ) {
        version.current++;
        audio.pause();
        audio.removeAttribute("src");
        audio.load();
        source.current = "";
        setLyrics("");
      } else if (action === "play")
        void play(next.ids[next.current], 0, false, playlist);
    } catch (e) {
      const conflict = e instanceof Error && e.message === "conflict";
      if (conflict) setQueueConflict(true);
      setMessage(
        conflict
          ? "Queue changed. Reload to sync."
          : "Could not save queue. Try again.",
      );
    } finally {
      setPending(false);
    }
  }
  function select(items: Song[], index: number, playlist?: string) {
    if (!queue || !items[index]) return;
    const positions =
      queued && queue.mode === "shuffle"
        ? queue.current === index
          ? history
          : [...history.slice(-99), queue.current]
        : [];
    void save(
      { ...queue, ids: items.map((s) => s.id), current: index },
      positions,
      "play",
      playlist,
    );
  }
  function editQueue(song: Song, index: number) {
    if (!queue || pending || incomplete) return;
    const ids = [...queue.ids];
    if (!queued) {
      ids.splice(queue.current + 1, 0, song.id);
      void save({ ...queue, ids }, [], "keep");
      return;
    }
    ids.splice(index, 1);
    const next = Math.max(
      0,
      Math.min(ids.length - 1, queue.current - Number(index < queue.current)),
    );
    void save(
      { ...queue, ids, current: next },
      [],
      // Removing the current position ends its session even if the next ID is identical.
      index !== queue.current ? "keep" : playing ? "play" : "reset",
    );
  }
  function step(action: Step) {
    if (!queue || incomplete) return;
    const next = advance(queue, history, action);
    if (next) void save({ ...queue, current: next.current }, next.history);
  }
  useEffect(() => {
    audio.onended = () => setEnded(true);
    return () => {
      audio.onended = null;
    };
  }, [audio]);
  const finish = useEffectEvent(() => {
    setEnded(false);
    // A transient write failure leaves the committed queue usable; a stale version does not.
    if (!queueConflict) step("ended");
  });
  useEffect(() => {
    // The song can finish while a mode change is in flight. Use the committed mode.
    if (ended && !pending) finish();
  }, [ended, pending]);
  function toggle() {
    if (!current) return;
    if (!audio.paused) audio.pause();
    else if (source.current !== current.id) void play(current.id);
    else if (Date.now() >= expires.current || audio.error)
      void play(current.id, audio.currentTime, true);
    else
      void audio.play().catch(() => setMessage("Playback failed. Try again."));
  }
  const mode = modes[queue?.mode ?? "sequence"];
  const ModeIcon = mode.icon;
  const controls = (
    <div className="controls">
      <button
        disabled={
          !current ||
          pending ||
          incomplete ||
          (queue?.mode === "shuffle" && entries.length > 1 && !history.length)
        }
        aria-label={t("Previous")}
        onClick={() => step("previous")}
      >
        <SkipBack />
      </button>
      <button
        className="primary"
        aria-label={t(playing ? "Pause" : "Play")}
        disabled={!current}
        onClick={toggle}
      >
        {playing ? <Pause fill="currentColor" /> : <Play fill="currentColor" />}
      </button>
      <button
        disabled={!current || pending || incomplete}
        aria-label={t("Next")}
        onClick={() => step("next")}
      >
        <SkipForward />
      </button>
      <button
        className="mode"
        aria-label={`${t("Playback mode")}: ${t(mode.label)}`}
        title={`${t(mode.label)} → ${t(modes[mode.next].label)}`}
        disabled={!queue || pending || incomplete}
        onClick={() =>
          queue && void save({ ...queue, mode: mode.next }, [], "keep")
        }
      >
        <ModeIcon />
      </button>
    </div>
  );
  const home = loc.pathname === "/";
  const [slot, setSlot] = useState(0);
  const placements = useQuery({
    queryKey: ["placements"],
    enabled: home,
    refetchInterval: 30000,
    queryFn: async ({ signal }) => {
      const active = await unwrap(api.GET("/me/placements", { signal }));
      if (!active.length) return [];
      const songs = await unwrap(
        api.GET("/search", {
          signal,
          params: { query: { ids: active.map((a) => a.id).join(",") } },
        }),
      );
      return active.flatMap((a) => {
        const song = songs.find((s) => s.id === a.id);
        return song ? [{ song, label: a.name }] : [];
      });
    },
  });
  const cards = home && !placements.error ? (placements.data ?? []) : [];
  const spotlight = cards[slot] ?? cards[0];
  const featured = spotlight?.song ?? list[0];
  const empty = queued
    ? "Your queue is empty"
    : query
      ? "No matches"
      : "No releases yet";
  return (
    <div className="shell">
      <aside>
        <Brand />
        <nav>
          <NavLink to="/" aria-label={t("Discover")} end>
            <Compass />
            {t("Discover")}
          </NavLink>
          <NavLink to="/library" aria-label={t("Library")}>
            <Library />
            {t("Library")}
          </NavLink>
          <NavLink to="/community" aria-label={t("Community")}>
            <Users />
            {t("Community")}
          </NavLink>
          <NavLink to="/queue" aria-label={t("Queue")}>
            <ListMusic />
            {t("Queue")}
            <small>{queue?.ids.length}</small>
          </NavLink>
        </nav>
        <div className="side-print print">
          <div className="disc" />
        </div>
        <small>JM MUSIC / 01</small>
      </aside>
      <main className="discover">
        <header>
          <Brand />
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const q = search.current?.value.trim();
              navigate(q ? `/search?q=${encodeURIComponent(q)}` : "/");
            }}
          >
            <Search />
            <input
              ref={search}
              key={query}
              defaultValue={query}
              type="search"
              aria-label={t("Search songs, artists or albums")}
              maxLength={120}
              placeholder={t("Search songs, artists or albums")}
            />
            <kbd>⌘ K</kbd>
          </form>
          <Tools logout={logout} />
        </header>
        {(library.error ||
          initial.error ||
          results.error ||
          restored.error ||
          (incomplete && restored.isSuccess)) && (
          <p role="alert">
            {t("Load failed")}{" "}
            <button onClick={() => location.reload()}>{t("Reload")}</button>
          </p>
        )}
        {message && (
          <p role="alert">
            {t(message)}{" "}
            <button onClick={() => location.reload()}>{t("Reload")}</button>
          </p>
        )}
        {(personal.error || personal.data.error) && (
          <p role="alert">
            {t(personal.error || "Load failed")}{" "}
            <button onClick={personal.refresh}>{t("Refresh")}</button>
          </p>
        )}
        {loc.pathname === "/community" ? (
          <Community
            tracks={
              current && !recent.has(current.id) ? [current, ...tracks] : tracks
            }
            current={current}
          />
        ) : shelf ? (
          <LibraryPanel
            library={personal}
            play={select}
            disabled={pending || !queue}
          />
        ) : (
          <>
            {query && (
              <div className="tabs">
                {(Object.keys(fields) as (keyof typeof fields)[]).map((k) => (
                  <button
                    key={k}
                    aria-pressed={field === k}
                    onClick={() => setField(k)}
                  >
                    {t(fields[k])}
                  </button>
                ))}
              </div>
            )}
            {collection && featured && (
              <section className="collection">
                <img src={featured.cover} alt="" />
                <div>
                  <small>
                    JM MUSIC /{" "}
                    {t(artist ? "Artist" : album ? "Album" : "Playlist")}
                  </small>
                  <h1>
                    {artist
                      ? featured.artist
                      : album
                        ? featured.album
                        : t("New releases")}
                  </h1>
                  {artist && (
                    <button
                      disabled={personal.busy || !personal.data.data}
                      aria-pressed={featured.artistFollowed}
                      onClick={() =>
                        void personal.favorite(
                          "artist",
                          artist,
                          featured.artistFollowed,
                        )
                      }
                    >
                      {t(featured.artistFollowed ? "Unfollow" : "Follow")}
                    </button>
                  )}
                  {album && (
                    <NavLink
                      className="credit-link"
                      to={"/artists/" + featured.artistId}
                    >
                      {featured.artist}
                    </NavLink>
                  )}
                  <p>
                    {list.length} ·{" "}
                    {time(list.reduce((n, s) => n + s.durationMs, 0) / 1000)}
                  </p>
                  <button
                    className="primary"
                    disabled={!queue || pending}
                    onClick={() => void select(list, 0)}
                  >
                    <Play fill="currentColor" />
                    {t("Play all")}
                  </button>
                </div>
              </section>
            )}
            {!queued && !query && !collection && (
              <section className="hero">
                <div
                  className="wash"
                  style={
                    featured
                      ? { backgroundImage: `url("${featured.cover}")` }
                      : undefined
                  }
                />
                <div className="info">
                  <span>
                    {spotlight?.label || "JM SELECTS"} /{" "}
                    {String(cards.indexOf(spotlight) + 1 || 1).padStart(2, "0")}
                  </span>
                  <h1>{featured?.name || t("Discover")}</h1>
                  <p>
                    {featured
                      ? `${featured.artist} · ${featured.album}`
                      : t("Start by publishing a track in Studio.")}
                  </p>
                  {featured && (
                    <button
                      className="primary"
                      disabled={pending || !queue}
                      onClick={() =>
                        spotlight
                          ? select([spotlight.song], 0)
                          : select(list, 0)
                      }
                    >
                      <Play fill="currentColor" />
                      {t("Listen now")}
                    </button>
                  )}
                  {cards.length > 1 && (
                    <div>
                      {cards.map((c, i) => (
                        <button
                          key={c.song.id}
                          onClick={() => setSlot(i)}
                          aria-pressed={c === spotlight}
                          aria-label={c.label}
                        >
                          {i + 1}
                        </button>
                      ))}
                    </div>
                  )}
                </div>
                <div className="sleeve">
                  {featured ? (
                    <img alt="" src={featured.cover} />
                  ) : (
                    <div className="print">
                      <div className="disc" />
                    </div>
                  )}
                </div>
              </section>
            )}
            {home && shared.length > 0 && (
              <section>
                <h2>{t("Playlist square")}</h2>
                <div className="tabs">
                  <button
                    onClick={() => setCategory("")}
                    aria-pressed={!category}
                  >
                    {t("Playlists")}
                  </button>
                  {[
                    ...new Map(
                      shared
                        .filter((p) => p.category)
                        .map((p) => [p.category!, p.label]),
                    ).entries(),
                  ].map(([key, label]) => (
                    <button
                      aria-pressed={category === key}
                      key={key}
                      onClick={() => setCategory(key)}
                    >
                      {label}
                    </button>
                  ))}
                </div>
                <div className="shelves">
                  {shared
                    .filter((p) => !category || p.category === category)
                    .sort((a, b) => Number(!!b.category) - Number(!!a.category))
                    .map((p) => {
                      const song = shelfSongs.data?.find(
                        (s) => s.id === p.ids[0],
                      );
                      return (
                        <NavLink key={p.id} to={"/library?playlist=" + p.id}>
                          {song && (
                            <img loading="lazy" src={song.cover} alt="" />
                          )}
                          <b>{p.name}</b>
                          <small>
                            {p.category
                              ? t("Editors’ picks") + " · " + p.label
                              : t("Playlist")}{" "}
                            · {p.ids.length}
                          </small>
                        </NavLink>
                      );
                    })}
                </div>
              </section>
            )}
            {featured && !queued && !query && (
              <div className="tabs credits">
                {!artist && (
                  <NavLink
                    className="credit-link"
                    to={"/artists/" + featured.artistId}
                  >
                    {featured.artist}
                  </NavLink>
                )}
                {!album && (
                  <NavLink
                    className="credit-link"
                    to={"/albums/" + featured.albumId}
                  >
                    {featured.album}
                  </NavLink>
                )}
              </div>
            )}
            {home && hotArtists.size > 0 && (
              <section>
                <h2>{t("Trending artists")}</h2>
                <div className="tabs">
                  {[...hotArtists.entries()].slice(0, 8).map(([id, name]) => (
                    <NavLink
                      key={id}
                      className="credit-link"
                      to={"/artists/" + id}
                    >
                      {name}
                    </NavLink>
                  ))}
                </div>
              </section>
            )}
            <div className="heading">
              <h2>
                {!queued && !query && !collection ? (
                  <NavLink to="/playlists/latest">
                    {t("New releases")}
                    <ArrowUpRight />
                  </NavLink>
                ) : (
                  t(queued ? "Queue" : query ? "Search results" : "All tracks")
                )}
              </h2>
              <button
                aria-label={t("Refresh")}
                onClick={() =>
                  void (
                    queued && ids ? restored : filtered ? results : library
                  ).refetch()
                }
              >
                <Disc3 />
              </button>
            </div>
            {library.isLoading ||
            initial.isLoading ||
            results.isLoading ||
            (queued && restored.isLoading) ? (
              <div className="skeleton" />
            ) : !list.length ? (
              <p className="empty">{t(empty)}</p>
            ) : (
              list.map((song, i) => (
                <div className="song-line" key={`${song.id}-${i}`}>
                  <button
                    className="track"
                    disabled={pending || !queue || (queued && incomplete)}
                    onClick={() => void select(list, i)}
                  >
                    <small>
                      {current?.id === song.id &&
                      playing &&
                      (!queued || i === queue?.current) ? (
                        <AudioLines />
                      ) : (
                        String(i + 1).padStart(2, "0")
                      )}
                    </small>
                    <img alt="" src={song.cover} />
                    <div>
                      <b>{song.name}</b>
                      <small>{song.artist}</small>
                    </div>
                    <span>{song.album}</span>
                    <small>{time(song.durationMs / 1000)}</small>
                    <Play />
                  </button>
                  <Like library={personal} song={song} />
                  <button
                    aria-label={t(queued ? "Remove" : "Play next")}
                    disabled={
                      pending ||
                      incomplete ||
                      (!queued && entries.length >= 100)
                    }
                    onClick={() => editQueue(song, i)}
                  >
                    {queued ? <Trash2 /> : <ListPlus />}
                  </button>
                </div>
              ))
            )}
          </>
        )}
      </main>
      <footer>
        <Dialog.Root>
          <Dialog.Trigger
            disabled={!current}
            className="current"
            aria-label={t("Now playing")}
          >
            {current ? (
              <>
                <img src={current.cover} alt="" />
                <div>
                  <b>{current.name}</b>
                  <small>{current.artist}</small>
                </div>
                <ArrowUpRight />
              </>
            ) : (
              <>
                <Disc3 />
                {t("No track selected")}
              </>
            )}
          </Dialog.Trigger>
          <Dialog.Portal>
            <Dialog.Overlay className="overlay" />
            <Dialog.Content aria-describedby={undefined} className="expanded">
              <Dialog.Close aria-label={t("Close")}>
                <X />
              </Dialog.Close>
              <section>
                <img src={current?.cover} alt="" />
                <Dialog.Title>{current?.name}</Dialog.Title>
                {current && (
                  <div className="bar credits">
                    <Dialog.Close asChild>
                      <NavLink to={"/artists/" + current.artistId}>
                        {current.artist}
                      </NavLink>
                    </Dialog.Close>
                    <Dialog.Close asChild>
                      <NavLink to={"/albums/" + current.albumId}>
                        {current.album}
                      </NavLink>
                    </Dialog.Close>
                  </div>
                )}
                {controls}
                <Progress audio={audio} />
                {current && (
                  <MediaActions key={current.id} song={current} audio={audio} />
                )}
                {message && <p role="alert">{t(message)}</p>}
              </section>
              <Lyrics audio={audio} text={lyrics} />
            </Dialog.Content>
          </Dialog.Portal>
        </Dialog.Root>
        <section>
          {controls}
          <Progress audio={audio} />
        </section>
        <div className="volume">
          <Volume2 />
          <input
            type="range"
            aria-label={t("Volume")}
            min={0}
            max={1}
            step={0.01}
            defaultValue={1}
            onChange={(e) => (audio.volume = e.target.valueAsNumber)}
          />
          <NavLink to="/queue" aria-label={t("Queue")}>
            <ListMusic />
          </NavLink>
        </div>
      </footer>
    </div>
  );
}
createRoot(document.getElementById("root")!).render(
  <BrowserRouter>
    <Access>{(logout) => <Listen logout={logout} />}</Access>
  </BrowserRouter>,
);
