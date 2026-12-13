import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { api, unwrap, type Song } from "@jm/api-client";

export function Curator({
  categories,
  songs,
}: {
  categories: { id: string; title: string; status: string }[];
  songs: Song[];
}) {
  const { t } = useTranslation();
  const [id, setID] = useState("");
  // A background refresh must not advance the version of an unsaved edit.
  const [version, setVersion] = useState(0);
  const [order, setOrder] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const lists = useQuery({
    queryKey: ["ops", "curated"],
    queryFn: () => unwrap(api.GET("/admin/collections")),
  });
  const current = lists.data?.find((p) => p.id === id);
  const available = songs.filter((s) => s.status === "published");
  if (lists.error)
    return (
      <button onClick={() => void lists.refetch()}>
        {t("Load failed")} · {t("Refresh")}
      </button>
    );
  if (!lists.data) return <p>…</p>;
  return (
    <>
      <h2>{t("Editors’ picks")}</h2>
      <select
        disabled={busy}
        aria-label={t("Playlist")}
        value={id}
        onChange={(e) => {
          const key = e.target.value;
          setID(key);
          const item = lists.data.find((p) => p.id === key);
          setVersion(item?.version ?? 0);
          setOrder(item?.ids ?? []);
          setError(false);
        }}
      >
        <option value="">{t("Create")}</option>
        {lists.data.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}
          </option>
        ))}
      </select>
      <form
        key={id}
        className="schedule"
        onSubmit={async (e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          const key = id || crypto.randomUUID().replaceAll("-", "");
          setBusy(true);
          setError(false);
          try {
            await unwrap(
              api.PUT("/admin/collections/{id}", {
                params: { path: { id: key } },
                body: {
                  name: String(f.get("name")),
                  category: String(f.get("category")),
                  public: f.has("public"),
                  ids: order,
                  version,
                },
              }),
            );
            setID(key);
            setVersion(version + 1);
            await lists.refetch({ throwOnError: true });
          } catch {
            setError(true);
          } finally {
            setBusy(false);
          }
        }}
      >
        <label>
          {t("Playlist")}
          <input
            disabled={busy}
            name="name"
            defaultValue={current?.name}
            maxLength={120}
            required
          />
        </label>
        <label>
          {t("Categories")}
          <select
            name="category"
            disabled={busy}
            required
            defaultValue={current?.category || ""}
          >
            <option value="">—</option>
            {current?.category &&
              !categories.some((c) => c.id === current.category) && (
                <option value={current.category}>{current.label}</option>
              )}
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {t(c.status)} · {c.title}
              </option>
            ))}
          </select>
        </label>
        <label>
          {t("Track")}
          <select
            disabled={busy || order.length >= 100}
            value=""
            onChange={(e) => setOrder([...order, e.target.value])}
          >
            <option value="" disabled>
              +
            </option>
            {available.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name} · {s.artist}
              </option>
            ))}
          </select>
        </label>
        <label>
          <input
            type="checkbox"
            disabled={busy}
            name="public"
            defaultChecked={current?.public}
          />
          {t("Public")}
        </label>
        <button
          disabled={busy || (!order.length && !id) || (!!id && !current)}
          className="primary"
        >
          {t("Save")}
        </button>
      </form>
      {error && <p role="alert">{t("Action failed. Refresh first.")}</p>}
      <ol>
        {order.map((key, i) => (
          <li key={i}>
            {available.find((s) => s.id === key)?.name ??
              t("Media unavailable")}{" "}
            <button
              disabled={busy || !i}
              aria-label={t("Move up")}
              onClick={() => {
                const next = order.slice();
                next.splice(i, 1);
                next.splice(i - 1, 0, key);
                setOrder(next);
              }}
            >
              ↑
            </button>
            <button
              disabled={busy}
              onClick={() => setOrder(order.filter((_, j) => j !== i))}
            >
              {t("Remove")}
            </button>
          </li>
        ))}
      </ol>
    </>
  );
}
