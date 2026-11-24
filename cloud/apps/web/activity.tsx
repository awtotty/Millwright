import { useEffect, useState } from "react";
import type { Change } from "../../packages/factory/control";
export function Activity({ factoryId }: { factoryId: string }) {
  const [changes, setChanges] = useState<Change[]>([]),
    [error, setError] = useState(""),
    [diff, setDiff] = useState<{ id: string; before: string; after: string }>();
  const view = async (id: string) => {
    try {
      const response = await fetch(
        "/api/factories/" + factoryId + "/changes/" + id,
      );
      if (!response.ok) throw Error("Snapshot unavailable");
      setDiff(await response.json());
    } catch (e) {
      setError((e as Error).message);
    }
  };
  useEffect(() => {
    let active = true;
    setChanges([]);
    if (!factoryId) return;
    const refresh = () =>
      fetch("/api/factories/" + factoryId + "/changes")
        .then(async (r) => {
          if (!r.ok) throw Error("Change history unavailable");
          const data = await r.json();
          if (active) {
            setChanges(data.changes);
            setError("");
          }
        })
        .catch((e) => {
          if (active) setError(e.message);
        });
    void refresh();
    const timer = setInterval(refresh, 2500);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [factoryId]);
  return (
    <section className="change-feed" aria-label="Factory changes">
      <div className="row">
        <h2>Change history</h2>
        <span className="stamp">Factory-scoped · persistent receipts</span>
      </div>
      <p className="muted">
        Helper-recorded changes and recovery copies. General file and shell
        operations appear in chat tool activity, not in this history.
      </p>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {!changes.length && !error && (
        <div className="empty">
          <h3>No helper-recorded changes</h3>
          <p>Script, skill, and schedule edits will appear here.</p>
        </div>
      )}
      {changes.map((c) => (
        <article className={"change-row " + c.status} key={c.id}>
          <div className="row">
            <strong>
              {c.kind === "source" ? "Source edit" : "Schedule update"} ·{" "}
              {c.target}
            </strong>
            <span
              className={
                "badge " + (c.status === "failed" ? "unavailable" : "")
              }
            >
              {c.status === "started" ? "Unconfirmed" : c.status}
            </span>
          </div>
          <p>{c.summary}</p>
          <div className="row stamp">
            <time>{new Date(c.at).toLocaleString()}</time>
            <code>
              {c.beforeHash.slice(0, 8)} → {c.afterHash.slice(0, 8)}
            </code>
          </div>
          {c.message && <p className="error">{c.message}</p>}
          <button onClick={() => void view(c.id)}>
            Inspect before / after ↗
          </button>
          {diff?.id === c.id && (
            <div className="diff-grid">
              <div>
                <h3>Before</h3>
                <pre>{diff.before || "(no entry)"}</pre>
              </div>
              <div>
                <h3>Intended after</h3>
                <pre>{diff.after || "(no entry)"}</pre>
              </div>
            </div>
          )}
          <details>
            <summary>Change receipt</summary>
            <code className="path">{c.id}</code>
          </details>
        </article>
      ))}
    </section>
  );
}
