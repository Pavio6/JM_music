import { useEffect, useRef, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { NavLink } from "react-router";
import { useTranslation } from "react-i18next";
import { Heart, Send, Trash2 } from "lucide-react";
import { api, unwrap, type Song } from "@jm/api-client";

const newID = () => crypto.randomUUID().replaceAll("-", "");
const directory = () => unwrap(api.GET("/me/community"));
type Person = Awaited<ReturnType<typeof directory>>["me"];

function useWrite() {
  const client = useQueryClient();
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  async function run(action: () => Promise<unknown>) {
    if (busy) return false;
    setBusy(true);
    setFailed(false);
    try {
      await action();
      await client.invalidateQueries({ queryKey: ["community"] });
      return true;
    } catch {
      setFailed(true);
      return false;
    } finally {
      setBusy(false);
    }
  }
  return {
    busy,
    run,
    error: failed && (
      <p role="alert">{t("Save failed. Check the fields and try again.")}</p>
    ),
  };
}

const lists = {
  showFollowers: "Followers",
  showFollowing: "Following",
  showPlaylists: "Shared playlists",
} as const;
function ProfileLinks({
  person,
  own = false,
}: {
  person: Person;
  own?: boolean;
}) {
  const { t } = useTranslation();
  const [section, setSection] = useState<
    "followers" | "following" | "playlists"
  >();
  const query = useQuery({
    queryKey: ["community", "links", person.id, section],
    enabled: !!section,
    gcTime: 0,
    refetchInterval: 15000,
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/me/profiles/{id}/{section}", {
          params: { path: { id: person.id, section: section! } },
          signal,
        }),
      ),
  });
  return (
    <div>
      {(["followers", "following", "playlists"] as const).map((k, i) => {
        const key = (
          ["showFollowers", "showFollowing", "showPlaylists"] as const
        )[i];
        if (!own && !person[key]) return null;
        return (
          <div key={key}>
            <button
              type="button"
              aria-expanded={section === k}
              onClick={() => setSection(section === k ? undefined : k)}
            >
              {t(lists[key])}
            </button>
            {section === k &&
              (query.error ? (
                <p role="alert">{t("Load failed")}</p>
              ) : query.isFetching ? (
                "…"
              ) : query.data?.length ? (
                query.data.map((x) =>
                  k === "playlists" ? (
                    <NavLink key={x.id} to={"/library?playlist=" + x.id}>
                      {x.name}
                    </NavLink>
                  ) : (
                    <p key={x.id}>{x.name}</p>
                  ),
                )
              ) : (
                <p>{t("No records")}</p>
              ))}
          </div>
        );
      })}
    </div>
  );
}
function Conversation({ peer, me }: { peer: Person; me: Person }) {
  const { t } = useTranslation();
  const { busy, run, error } = useWrite();
  const [before, setBefore] = useState<number>();
  const [draft, setDraft] = useState("");
  const [picture, setPicture] = useState<File>();
  const key = useRef("");
  const params = { path: { id: peer.id }, query: { before } };
  const messages = useQuery({
    queryKey: ["community", "thread", peer.id, before],
    queryFn: () => unwrap(api.GET("/me/conversations/{id}", { params })),
  });
  const items = messages.data ?? [];
  const unseen = items.find((m) => !m.mine && !m.read && !m.recalled);
  return (
    <section className="card">
      <div className="bar">
        <h2>{peer.alias || t("Private")}</h2>
        <button
          disabled={busy}
          onClick={() => {
            if (confirm(t("Clear only my history?")))
              void run(() =>
                unwrap(
                  api.DELETE("/me/conversations/{id}", {
                    params: { path: { id: peer.id } },
                  }),
                ),
              );
          }}
        >
          {t("Clear history")}
        </button>
      </div>
      {error}
      {messages.error && <p role="alert">{t("Load failed")}</p>}
      {items.length === 30 && (
        <button onClick={() => setBefore(items.at(-1)?.seq)}>
          {t("Older")}
        </button>
      )}
      {before && (
        <button onClick={() => setBefore(undefined)}>{t("Latest")}</button>
      )}
      {!items.length && (
        <small>{t(messages.isLoading ? "…" : "No messages")}</small>
      )}
      {items
        .slice()
        .reverse()
        .map((m) => (
          <div className={m.mine ? "bubble mine" : "bubble"} key={m.id}>
            {m.picture ? (
              <img
                loading="lazy"
                alt={t("Shared picture")}
                src={`/api/v1/me/pictures/${m.id}`}
              />
            ) : (
              <p>{m.recalled ? t("Message recalled") : m.text}</p>
            )}
            {m.mine && !m.recalled && (
              <>
                <small>{t(m.read ? "Read" : "Sent")}</small>
                <button
                  disabled={busy}
                  onClick={() =>
                    void run(() =>
                      unwrap(
                        api.DELETE("/me/messages/{id}", {
                          params: { path: { id: m.id } },
                        }),
                      ),
                    )
                  }
                >
                  {t("Recall")}
                </button>
              </>
            )}
          </div>
        ))}
      {unseen && (
        <button
          disabled={busy}
          onClick={() =>
            void run(() =>
              unwrap(
                api.PUT("/me/messages/{id}", {
                  params: { path: { id: unseen.id } },
                }),
              ),
            )
          }
        >
          {t("Mark read")}
        </button>
      )}
      {me.public && peer.inbox ? (
        <form
          className="bar"
          onSubmit={async (e) => {
            e.preventDefault();
            const form = e.currentTarget;
            key.current ||= newID();
            if (
              await run(() =>
                unwrap(
                  picture
                    ? api.PUT("/me/conversations/{peer}/pictures/{id}", {
                        params: { path: { peer: peer.id, id: key.current } },
                        headers: { "Content-Type": "application/octet-stream" },
                        body: "",
                        bodySerializer: () => picture,
                      })
                    : api.POST("/me/conversations/{id}", {
                        params: { path: { id: peer.id } },
                        body: { id: key.current, text: draft },
                      }),
                ),
              )
            ) {
              key.current = "";
              form.reset();
              setPicture(undefined);
              setDraft("");
              setBefore(undefined);
            }
          }}
        >
          <input
            disabled={busy || !!picture}
            value={draft}
            onChange={(e) => {
              setDraft(e.target.value);
              key.current = "";
            }}
            maxLength={1000}
            required
            aria-label={t("Message")}
            placeholder={t("Message")}
          />
          <input
            type="file"
            aria-label={t("Shared picture")}
            disabled={busy || !!draft}
            accept="image/png,image/jpeg"
            onChange={(e) => {
              setPicture(e.target.files?.[0]);
              key.current = "";
            }}
          />
          <button
            disabled={busy || (!draft.trim() && !picture)}
            className="primary"
          >
            <Send />
            {t("Send")}
          </button>
        </form>
      ) : (
        <p>{t("Messaging disabled")}</p>
      )}
    </section>
  );
}

function Discussion({ song }: { song: string }) {
  const { t } = useTranslation();
  const { busy, run, error } = useWrite();
  const [reply, setReply] = useState("");
  const [before, setBefore] = useState<number>();
  const comments = useQuery({
    queryKey: ["community", "comments", song, before],
    queryFn: () =>
      unwrap(
        api.GET("/me/comments/{id}", {
          params: { path: { id: song }, query: { before } },
        }),
      ),
  });
  return (
    <section className="card">
      {error}
      {comments.error && <p role="alert">{t("Load failed")}</p>}
      <form
        className="bar"
        onSubmit={async (e) => {
          e.preventDefault();
          const form = e.currentTarget;
          const text = String(new FormData(form).get("text"));
          if (
            await run(() =>
              unwrap(
                api.POST("/me/comments/{id}", {
                  params: { path: { id: song } },
                  body: { parent: reply, text },
                }),
              ),
            )
          ) {
            form.reset();
            setReply("");
            setBefore(undefined);
          }
        }}
      >
        <input
          name="text"
          aria-label={t("Comment")}
          maxLength={1000}
          required
          disabled={busy}
        />
        <button disabled={busy} className="primary">
          {t(reply ? "Reply" : "Comment")}
        </button>
        {reply && (
          <button type="button" onClick={() => setReply("")}>
            {t("Cancel")}
          </button>
        )}
      </form>
      {comments.data?.map((c) => {
        const params = { path: { id: c.id } };
        return (
          <article key={c.id}>
            {c.parent && <blockquote>{c.parent}</blockquote>}
            <b>{c.author || t("Listener")}</b>
            <p>{c.text}</p>
            <button
              aria-label={t("Like comment")}
              aria-pressed={c.liked}
              disabled={busy}
              onClick={() =>
                void run(() =>
                  c.liked
                    ? unwrap(api.DELETE("/me/likes/{id}", { params }))
                    : unwrap(api.PUT("/me/likes/{id}", { params })),
                )
              }
            >
              <Heart />
              {c.likes}
            </button>
            <button
              aria-pressed={c.id === reply}
              onClick={() => setReply(c.id)}
            >
              {t("Reply")}
            </button>
          </article>
        );
      })}
      {comments.data?.length === 30 && (
        <button onClick={() => setBefore(comments.data?.at(-1)?.seq)}>
          {t("Older")}
        </button>
      )}
      {before && (
        <button onClick={() => setBefore(undefined)}>{t("Latest")}</button>
      )}
    </section>
  );
}

export function Community({
  tracks,
  current,
}: {
  tracks: Song[];
  current?: Song;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: ["community", "directory"],
    queryFn: directory,
  });
  const { busy, run, error } = useWrite();
  const [tab, setTab] = useState("Profile");
  const [peer, setPeer] = useState("");
  const [song, setSong] = useState(current?.id ?? "");
  const [online, setOnline] = useState(false);
  const [shared, setShared] = useState<boolean>();
  const [picture, setPicture] = useState(0);
  useEffect(() => {
    let closed = false;
    let socket: WebSocket;
    let timer: number;
    let after = 0;
    async function catchUp() {
      // Revalidate cached pages after a gap, including pages with older recalled messages.
      while (!closed) {
        const events = await unwrap(
          api.GET("/me/changes", { params: { query: { after } } }),
        );
        if (!events.length) break;
        after = Math.max(after, events[events.length - 1].revision);
        if (events.length < 100) break;
      }
      if (!closed) await client.invalidateQueries({ queryKey: ["community"] });
    }
    // Refresh only through authenticated HTTP; events contain no private payload.
    function connect() {
      socket = new WebSocket(
        `${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/v1/me/events`,
      );
      socket.onmessage = () => {
        setOnline(true);
        void catchUp().catch(() => setOnline(false));
      };
      socket.onclose = () => {
        if (!closed) {
          setOnline(false);
          timer = window.setTimeout(connect, 3000);
        }
      };
    }
    connect();
    return () => {
      closed = true;
      clearTimeout(timer);
      socket.close();
    };
  }, [client]);
  if (!query.data)
    return <p role="status">{t(query.error ? "Load failed" : "…")}</p>;
  const { me, people, feedback } = query.data;
  const selected = people.find((p) => p.id === peer);
  const visible = shared ?? me.public;
  const selectedSong = song || tracks[0]?.id;
  return (
    <section className="community">
      <div className="heading">
        <h1>{t("Community")}</h1>
        <small role="status">{t(online ? "Connected" : "Reconnecting")}</small>
      </div>
      <div className="tabs">
        {["Profile", "Messages", "Comments", "Feedback"].map((name) => (
          <button
            key={name}
            aria-pressed={name === tab}
            onClick={() => setTab(name)}
          >
            {t(name)}
            {name === "Messages" &&
              ` · ${people.reduce((n, p) => n + p.unread, 0)}`}
          </button>
        ))}
      </div>
      {error}
      {tab === "Profile" && (
        <>
          <section className="card">
            {me.avatar && (
              <img
                className="portrait"
                alt={t("Avatar")}
                src={`/api/v1/me/avatars/${me.id}?v=${picture}`}
              />
            )}
            <label>
              {t("Avatar")} · JPEG / PNG · 2 MiB
              <input
                type="file"
                disabled={busy}
                accept="image/jpeg,image/png"
                onChange={async (e) => {
                  const file = e.target.files?.[0];
                  if (
                    file &&
                    (await run(() =>
                      unwrap(
                        api.PUT("/me/avatar", {
                          headers: {
                            "Content-Type": "application/octet-stream",
                          },
                          body: "",
                          bodySerializer: () => file,
                        }),
                      ),
                    ))
                  )
                    setPicture((v) => v + 1);
                }}
              />
            </label>
          </section>
          <form
            className="card"
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              void run(() =>
                unwrap(
                  api.PUT("/me/profile", {
                    body: {
                      alias: String(f.get("alias")),
                      bio: String(f.get("bio")),
                      public: visible,
                      inbox: visible && f.has("inbox"),
                      showFollowers: visible && f.has("showFollowers"),
                      showFollowing: visible && f.has("showFollowing"),
                      showPlaylists: visible && f.has("showPlaylists"),
                    },
                  }),
                ),
              );
            }}
          >
            <label>
              {t("Display name")}
              <input
                name="alias"
                maxLength={60}
                required={visible}
                defaultValue={me.alias}
              />
            </label>
            <label>
              {t("About me")}
              <input name="bio" maxLength={240} defaultValue={me.bio} />
            </label>
            <label>
              <input
                type="checkbox"
                checked={visible}
                onChange={(e) => setShared(e.target.checked)}
              />
              {t("Public profile")}
            </label>
            <label>
              <input
                type="checkbox"
                name="inbox"
                disabled={!visible}
                defaultChecked={me.inbox}
              />
              {t("Allow direct messages")}
            </label>
            {(Object.keys(lists) as (keyof typeof lists)[]).map((k) => (
              <label key={k}>
                <input
                  type="checkbox"
                  name={k}
                  disabled={!visible}
                  defaultChecked={me[k]}
                />
                {t("Public")} · {t(lists[k])}
              </label>
            ))}
            <button className="primary" disabled={busy}>
              {t("Save")}
            </button>
          </form>
          <ProfileLinks person={me} own />
          <form
            className="card"
            onSubmit={async (e) => {
              e.preventDefault();
              const form = new FormData(e.currentTarget);
              if (
                await run(() =>
                  unwrap(
                    api.PUT("/me/password", {
                      body: {
                        current: String(form.get("current")),
                        password: String(form.get("password")),
                      },
                    }),
                  ),
                )
              )
                location.reload();
            }}
          >
            <label>
              {t("Current password")}
              <input
                name="current"
                type="password"
                required
                autoComplete="current-password"
              />
            </label>
            <label>
              {t("New password")}
              <input
                type="password"
                name="password"
                required
                minLength={12}
                autoComplete="new-password"
              />
            </label>
            <button disabled={busy}>{t("Change password")}</button>
          </form>
        </>
      )}
      {tab === "Messages" && (
        <div className="contacts">
          <section className="card">
            {!people.length && <p>{t("No contacts")}</p>}
            {people.map((p) => {
              const params = { path: { id: p.id } };
              return (
                <article key={p.id}>
                  {p.avatar && (
                    <img
                      className="portrait"
                      alt=""
                      src={`/api/v1/me/avatars/${p.id}`}
                    />
                  )}
                  <button
                    aria-pressed={peer === p.id}
                    onClick={() => setPeer(p.id)}
                  >
                    {p.alias || t("Private")} · {p.unread}
                    {p.online && ` · ${t("Online")}`}
                  </button>
                  <p>{p.bio}</p>
                  {p.public && <ProfileLinks person={p} />}
                  {p.follower && <small>{t("Follows you")}</small>}
                  {me.public && p.public && (
                    <button
                      disabled={busy}
                      onClick={() =>
                        void run(() =>
                          p.following
                            ? unwrap(api.DELETE("/me/follows/{id}", { params }))
                            : unwrap(api.PUT("/me/follows/{id}", { params })),
                        )
                      }
                    >
                      {t(p.following ? "Unfollow" : "Follow")}
                    </button>
                  )}
                </article>
              );
            })}
          </section>
          {selected && (
            <Conversation key={selected.id} peer={selected} me={me} />
          )}
        </div>
      )}
      {tab === "Comments" && (
        <>
          <select
            aria-label={t("Track")}
            value={selectedSong}
            onChange={(e) => setSong(e.target.value)}
          >
            {tracks.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
          {selectedSong ? (
            <Discussion key={selectedSong} song={selectedSong} />
          ) : (
            <p>{t("No tracks yet")}</p>
          )}
        </>
      )}
      {tab === "Feedback" && (
        <section className="card">
          {[{ id: "", text: "", reply: "" }, ...feedback].map((item) => (
            <form
              key={item.id}
              className="bar"
              onSubmit={async (e) => {
                e.preventDefault();
                const form = e.currentTarget;
                const text = String(new FormData(form).get("text"));
                if (
                  (await run(() =>
                    unwrap(
                      api.PUT("/me/feedback/{id}", {
                        params: { path: { id: item.id || newID() } },
                        body: { text },
                      }),
                    ),
                  )) &&
                  !item.id
                )
                  form.reset();
              }}
            >
              {item.reply ? (
                <>
                  <p>{item.text}</p>
                  <blockquote>{item.reply}</blockquote>
                </>
              ) : (
                <>
                  <input
                    name="text"
                    aria-label={t(item.id ? "Edit feedback" : "New feedback")}
                    disabled={busy}
                    required
                    maxLength={1000}
                    defaultValue={item.text}
                  />
                  <button disabled={busy}>
                    {t(item.id ? "Save" : "Send")}
                  </button>
                  {item.id && (
                    <button
                      type="button"
                      disabled={busy}
                      aria-label={t("Remove")}
                      onClick={() =>
                        void run(() =>
                          unwrap(
                            api.DELETE("/me/feedback/{id}", {
                              params: { path: { id: item.id } },
                            }),
                          ),
                        )
                      }
                    >
                      <Trash2 />
                    </button>
                  )}
                </>
              )}
            </form>
          ))}
        </section>
      )}
    </section>
  );
}
