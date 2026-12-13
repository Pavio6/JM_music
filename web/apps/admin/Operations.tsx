import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { RefreshCw } from "lucide-react";
import { api, unwrap, type OperationInput } from "@jm/api-client";

import { Curator } from "./Curator";
const sections = [
  "Overview",
  "Tracks",
  "Videos",
  "Category mix",
  "Artists",
  "Albums",
  "Placements",
  "Categories",
  "Filters",
  "Listeners",
  "Feedback",
  "Comments",
  "Jobs",
  "Daily plays",
  "Top tracks",
  "Audit",
];
function actions(section: string, status: string): OperationInput["action"][] {
  switch (section) {
    case "Categories":
      return ["removeCategory"];
    case "Artists":
      return ["renameArtist"];
    case "Albums":
      return ["renameAlbum"];
    case "Placements":
      return ["removePlacement"];
    case "Filters":
      return ["removeTerm"];
    case "Listeners":
      return status === "Enabled" ? ["disable", "revoke"] : ["enable"];
    case "Videos":
      return [status === "Visible" ? "hideVideo" : "showVideo"];
    case "Tracks":
      return status === "retired"
        ? ["recover"]
        : status === "draft"
          ? ["publish", "rename", "retire"]
          : ["unpublish", "rename"];
    case "Open feedback":
    case "Replied feedback":
    case "Feedback":
      return status === "Open" ? ["reply"] : [];
    case "Comments":
      return status === "Visible" ? ["hide"] : ["restore"];
    case "Jobs":
      return status === "failed" ? ["retry"] : [];
    default:
      return [];
  }
}
export function Operations({ readOnly }: { readOnly: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const [page, setPage] = useState(1);
  const [section, setSection] = useState(sections[0]);
  const [album, setAlbum] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const tracks = useQuery({
    queryKey: ["studio"],
    enabled:
      (section === "Placements" ||
        section === "Categories" ||
        section === "Albums") &&
      !readOnly,
    queryFn: () => unwrap(api.GET("/admin/songs")),
  });
  const view = useQuery({
    queryKey: ["ops", section, page],
    queryFn: () =>
      unwrap(
        api.GET("/admin/operations", { params: { query: { section, page } } }),
      ),
  });
  function go(s: string, p = 1) {
    setSection(s);
    setAlbum("");
    setPage(p);
    setSelected([]);
    setError(false);
  }
  async function apply(
    action: OperationInput["action"],
    ids: string[],
    initial = "",
  ) {
    if (busy || readOnly || !ids.length) return;
    let text = action === "moveTrack" ? album : "";
    if (
      action === "reply" ||
      action === "blockTerm" ||
      action.startsWith("add") ||
      action.startsWith("rename")
    ) {
      text = prompt(t(action), initial)?.trim() ?? "";
      if (!text) return;
    } else if (!confirm(`${t("Apply changes?")} ${t(action)} × ${ids.length}`))
      return;
    setBusy(true);
    setError(false);
    try {
      await unwrap(api.POST("/admin/actions", { body: { action, ids, text } }));
      setSelected([]);
      await Promise.all([
        client.invalidateQueries({ queryKey: ["ops"] }),
        client.invalidateQueries({ queryKey: ["studio"] }),
        client.invalidateQueries({ queryKey: ["artists"] }),
        client.invalidateQueries({ queryKey: ["albums"] }),
      ]);
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  }
  const data = view.data;
  const overview = section === "Overview";
  return (
    <main className="operations">
      <div className="title">
        <h1>{t("Operations")}</h1>
        {readOnly && <strong>{t("Read only")}</strong>}
        <button
          aria-label={t("Refresh")}
          onClick={() => {
            setSelected([]);
            setError(false);
            void view.refetch();
          }}
        >
          <RefreshCw />
        </button>
      </div>
      <nav>
        {sections.map((s) => (
          <button
            key={s}
            aria-pressed={s === section}
            disabled={busy}
            onClick={() => go(s)}
          >
            {t(s)}
          </button>
        ))}
      </nav>
      {section.endsWith("feedback") || section === "Feedback" ? (
        <nav>
          {["Feedback", "Open feedback", "Replied feedback"].map((s) => (
            <button
              key={s}
              disabled={busy}
              aria-pressed={section === s}
              onClick={() => go(s)}
            >
              {t(s)}
            </button>
          ))}
        </nav>
      ) : null}
      {!readOnly && section === "Albums" && view.data && (
        <form
          className="schedule"
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            void apply("moveTrack", [String(f.get("track"))]);
          }}
        >
          <label>
            {t("Draft")}
            <select required name="track">
              {tracks.data
                ?.filter((s) => s.status === "draft")
                .map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} · {s.album}
                  </option>
                ))}
            </select>
          </label>
          <label>
            {t("Album")}
            <select
              value={album}
              required
              onChange={(e) => setAlbum(e.target.value)}
            >
              <option value="">—</option>
              {view.data.rows.map((row) => (
                <option key={row.id} value={row.id}>
                  {row.title} · {row.detail}
                </option>
              ))}
            </select>
          </label>
          <button disabled={busy}>{t("moveTrack")}</button>
        </form>
      )}
      {!readOnly && section === "Categories" && view.data && (
        <>
          {(["addTag", "addGenre", "addRegion"] as const).map((a) => (
            <button
              key={a}
              disabled={busy}
              onClick={() =>
                void apply(a, [crypto.randomUUID().replaceAll("-", "")])
              }
            >
              {t(a)}
            </button>
          ))}
          <Curator categories={view.data.rows} songs={tracks.data ?? []} />
        </>
      )}
      {!readOnly && section === "Filters" && (
        <button
          className="primary"
          disabled={busy}
          onClick={() =>
            void apply("blockTerm", [crypto.randomUUID().replaceAll("-", "")])
          }
        >
          {t("blockTerm")}
        </button>
      )}
      {!readOnly && section === "Placements" && (
        <form
          className="schedule"
          onSubmit={async (e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            const seconds = (field: string) =>
              Math.floor(new Date(String(f.get(field))).getTime() / 1000);
            setBusy(true);
            setError(false);
            try {
              await unwrap(
                api.PUT("/admin/placements/{id}", {
                  params: { path: { id: String(f.get("song")) } },
                  body: {
                    label: String(f.get("label")),
                    start: seconds("start"),
                    end: seconds("end"),
                    priority: Number(f.get("priority")),
                  },
                }),
              );
              await view.refetch({ throwOnError: true });
            } catch {
              setError(true);
            } finally {
              setBusy(false);
            }
          }}
        >
          <label>
            {t("Track")}
            <select name="song" required>
              {tracks.data
                ?.filter((s) => s.status === "published")
                .map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} · {s.artist}
                  </option>
                ))}
            </select>
          </label>
          <label>
            {t("Label")}
            <input name="label" maxLength={60} required />
          </label>
          <label>
            {t("Start")}
            <input type="datetime-local" required name="start" />
          </label>
          <label>
            {t("End")}
            <input type="datetime-local" required name="end" />
          </label>
          <label>
            {t("Priority")}
            <input
              type="number"
              min={1}
              max={999}
              defaultValue={1}
              name="priority"
              required
            />
          </label>
          <button disabled={busy} className="primary">
            {t("Schedule")}
          </button>
        </form>
      )}
      {(view.error || tracks.error) && <p role="alert">{t("Load failed")}</p>}
      {error && <p role="alert">{t("Action failed. Refresh first.")}</p>}
      {view.isLoading && <p>…</p>}
      {data && (
        <>
          <small>
            {t("Updated")} {new Date(data.asOf).toLocaleString(i18n.language)} ·{" "}
            {data.total}
          </small>
          {selected.length > 0 && (
            <div>
              {(["publish", "unpublish"] as const).map((a) => (
                <button
                  key={a}
                  disabled={busy}
                  onClick={() => void apply(a, selected)}
                >
                  {t(a)} · {selected.length}
                </button>
              ))}
            </div>
          )}
          {!data.rows.length && <p className="empty">{t("No records")}</p>}
          <section className={overview ? "metrics" : "records"}>
            {data.rows.map((row) => (
              <article key={row.id}>
                {!readOnly && section === "Tracks" && (
                  <input
                    type="checkbox"
                    aria-label={t("Select row")}
                    disabled={busy}
                    checked={selected.includes(row.id)}
                    onChange={(e) =>
                      setSelected(
                        e.target.checked
                          ? [...selected, row.id]
                          : selected.filter((id) => id !== row.id),
                      )
                    }
                  />
                )}
                <div>
                  <strong>
                    {overview || section === "Audit" || section === "Jobs"
                      ? t(row.title)
                      : row.title}
                  </strong>
                  <p>{row.detail}</p>
                </div>
                <span>{t(row.status)}</span>
                {!readOnly && section === "Listeners" && row.detail && (
                  <button
                    disabled={busy}
                    onClick={() =>
                      void apply("renameListener", [row.id], row.detail)
                    }
                  >
                    {t("renameListener")}
                  </button>
                )}
                {!readOnly &&
                  actions(section, row.status).map((a) => (
                    <button
                      key={a}
                      disabled={busy}
                      onClick={() =>
                        void apply(
                          a,
                          [row.id],
                          a.startsWith("rename") ? row.title : "",
                        )
                      }
                    >
                      {t(a)}
                    </button>
                  ))}
              </article>
            ))}
          </section>
          {data.total > 20 && (
            <nav>
              <button
                disabled={busy || page === 1}
                onClick={() => go(section, page - 1)}
              >
                {t("Previous")}
              </button>
              {page} / {Math.ceil(data.total / 20)}
              <button
                disabled={busy || page * 20 >= data.total}
                onClick={() => go(section, page + 1)}
              >
                {t("Next")}
              </button>
            </nav>
          )}
        </>
      )}
    </main>
  );
}
