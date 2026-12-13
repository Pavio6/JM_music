import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { RefreshCw } from "lucide-react";
import { api, unwrap, type OperationInput } from "@jm/api-client";

const sections = [
  "Overview",
  "Tracks",
  "Listeners",
  "Feedback",
  "Comments",
  "Jobs",
  "Daily plays",
  "Audit",
];
function actions(section: string, status: string): OperationInput["action"][] {
  switch (section) {
    case "Listeners":
      return status === "Enabled" ? ["disable", "revoke"] : ["enable"];
    case "Tracks":
      return [status === "draft" ? "publish" : "unpublish", "rename"];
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
  const { t } = useTranslation();
  const client = useQueryClient();
  const [page, setPage] = useState(1);
  const [section, setSection] = useState(sections[0]);
  const [selected, setSelected] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const view = useQuery({
    queryKey: ["ops", section, page],
    queryFn: () =>
      unwrap(
        api.GET("/admin/operations", { params: { query: { section, page } } }),
      ),
  });
  function go(s: string, p = 1) {
    setSection(s);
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
    let text = "";
    if (action === "reply" || action === "rename") {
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
      {view.error && <p role="alert">{t("Load failed")}</p>}
      {error && <p role="alert">{t("Action failed. Refresh first.")}</p>}
      {view.isLoading && <p>…</p>}
      {data && (
        <>
          <small>
            {t("Updated")} {new Date(data.asOf).toLocaleString()} · {data.total}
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
                {!readOnly &&
                  actions(section, row.status).map((a) => (
                    <button
                      key={a}
                      disabled={busy}
                      onClick={() =>
                        void apply(a, [row.id], a === "rename" ? row.title : "")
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
