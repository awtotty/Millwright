import { useEffect, useState } from "react";
import { api } from "./api";
export function Execution({
  factoryId,
  writable,
}: {
  factoryId: string;
  writable: boolean;
}) {
  const [data, setData] = useState<any>(),
    [error, setError] = useState(""),
    [notice, setNotice] = useState(""),
    [busy, setBusy] = useState(""),
    [log, setLog] = useState<any>();
  useEffect(() => {
    if (log)
      document
        .querySelector(".execution-log")
        ?.scrollIntoView({ behavior: "smooth", block: "start" });
  }, [log]);
  const refresh = async () =>
    setData(await api("factories/" + factoryId + "/execution"));
  useEffect(() => {
    let active = true;
    setData(undefined);
    setLog(undefined);
    setError("");
    const load = () =>
      api("factories/" + factoryId + "/execution")
        .then((value) => {
          if (active) {
            setData(value);
            setError("");
          }
        })
        .catch((e) => {
          if (active) setError(e.message);
        });
    void load();
    const timer = setInterval(load, 5000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [factoryId]);
  const toggle = async (w: any) => {
    const paused = !w.dispatch.ownPaused;
    if (
      !window.confirm(
        paused
          ? "Pause new launches? Running jobs continue. Dependent workers may also be blocked."
          : "Resume dispatch? The next poll may launch work. Dependency pauses will not be removed.",
      )
    )
      return;
    setBusy(w.id);
    try {
      const result = await api(
        "factories/" + factoryId + "/execution/" + w.id + "/dispatch",
        {
          method: "POST",
          headers: { "content-type": "application/json" },
          body: JSON.stringify({ paused, revision: w.dispatch.revision }),
        },
      );
      setNotice(result.message);
      await refresh();
      setError("");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy("");
    }
  };
  const showLog = async (workerId: string, name: string) => {
    try {
      setLog(
        await api(
          "factories/" +
            factoryId +
            "/execution/" +
            workerId +
            "/logs/" +
            encodeURIComponent(name),
        ),
      );
    } catch (e) {
      setError((e as Error).message);
    }
  };
  return (
    <section className="execution-view" aria-label="Factory execution">
      <div className="row">
        <h2>Execution</h2>
        <span className="stamp">
          {data
            ? "Observed " + new Date(data.sampledAt).toLocaleTimeString()
            : "Loading…"}{" "}
          · refreshes every 5s
        </span>
      </div>
      <p className="muted">
        Execution-plane state only. Pausing stops new launches, not running
        jobs.
      </p>
      {error && (
        <p className="notice error" role="alert">
          {error} Previous data may be stale.
        </p>
      )}
      {notice && (
        <p className="notice" role="status">
          {notice}
        </p>
      )}
      {data && (
        <>
          <p className="stamp">{data.limitations}</p>
          <article>
            <h3>Running agent services</h3>
            {data.running === null ? (
              <p className="error">{data.serviceError}</p>
            ) : !data.running.length ? (
              <p className="muted">None observed.</p>
            ) : (
              data.running.map((r: any) => (
                <div className="execution-record" key={r.id}>
                  <code>{r.id}</code>
                  <span>
                    {r.workerIds.join(", ") || "Unattributed"} · {r.attribution}
                  </span>
                </div>
              ))
            )}
          </article>
          {data.workers.map((w: any) => (
            <article className="execution-worker" key={w.id}>
              <div className="row">
                <h2>{w.name}</h2>
                <span className="badge">
                  {!w.supported
                    ? "Unsupported"
                    : w.error
                      ? "Unavailable"
                      : w.dispatch.effectivePaused
                        ? "Paused"
                        : "Dispatch enabled"}
                </span>
              </div>
              {!w.supported ? (
                <p className="muted">
                  No execution profile registered. This adapter does not invent
                  queue or pause behavior for arbitrary scripts.
                </p>
              ) : w.error ? (
                <p className="error">{w.error}</p>
              ) : (
                <>
                  <p className="muted">
                    Configured capacity: {w.capacity || "Not declared"}
                  </p>
                  {w.dispatch.blockers.length > 0 && (
                    <p className="stamp">
                      Pause blockers: {w.dispatch.blockers.join(", ")}
                    </p>
                  )}
                  <button
                    disabled={
                      !writable ||
                      !!busy ||
                      !w.dispatch.supported ||
                      (!w.dispatch.ownPaused && w.dispatch.effectivePaused)
                    }
                    onClick={() => void toggle(w)}
                  >
                    {busy === w.id
                      ? "Updating…"
                      : w.dispatch.ownPaused
                        ? "Resume dispatch"
                        : "Pause dispatch"}
                  </button>
                  {!writable && <span className="stamp"> Inspection mode</span>}
                  {!w.dispatch.supported && (
                    <span className="stamp"> Pause/resume unsupported</span>
                  )}
                  <div className="execution-counts">
                    <span>Delivery entries: {w.queue.total}</span>
                    <span>Quarantined records: {w.failed.total}</span>
                    <span>Outcome markers: {w.completed.total}</span>
                  </div>
                  {[
                    {
                      title: "Deliveries (may include in-flight work)",
                      value: w.queue,
                    },
                    {
                      title: "Quarantined deliveries (may be historical)",
                      value: w.failed,
                    },
                    {
                      title:
                        "Reported outcomes (not a complete attempt history)",
                      value: w.completed,
                    },
                  ].map((group) => (
                    <details key={group.title}>
                      <summary>
                        {group.title} · {group.value.total}
                      </summary>
                      {group.value.items.map((item: any) => (
                        <div className="execution-record" key={item.id}>
                          <strong>{item.id}</strong>
                          <span>
                            {item.kind} · record mtime{" "}
                            {item.modifiedAt || "unknown"}
                          </span>
                          <pre>{JSON.stringify(item.data, null, 2)}</pre>
                        </div>
                      ))}
                      {group.value.limited && (
                        <p className="stamp">Limited to 100 recent records.</p>
                      )}
                    </details>
                  ))}
                  <details>
                    <summary>Logs · {w.logs.length}</summary>
                    <div className="source-actions">
                      {w.logs.map((name: string) => (
                        <button
                          key={name}
                          onClick={() => void showLog(w.id, name)}
                        >
                          {name}
                        </button>
                      ))}
                    </div>
                  </details>
                </>
              )}
            </article>
          ))}
        </>
      )}
      {log && (
        <article className="execution-log">
          <div className="row">
            <h2>
              {log.workerId} / {log.name}
            </h2>
            <button onClick={() => setLog(undefined)}>Close</button>
          </div>
          <p className="path">{log.source}</p>
          <p className="stamp">
            Modified {log.modifiedAt} ·{" "}
            {log.truncated ? "tail truncated" : "complete file"} · {log.warning}
          </p>
          <pre>{log.text || "(empty)"}</pre>
        </article>
      )}
    </section>
  );
}
