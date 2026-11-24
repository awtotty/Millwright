import React, { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import type {
  Description,
  Observation,
  Evidence,
} from "../../packages/factory/index";
import { Chat } from "./chat";
import { AgentSettingsPage } from "./settings";
import { Activity } from "./activity";
import { Execution } from "./execution";
import { NewFactory } from "./new-factory";
import { api } from "./api";
import "./style.css";
const statusLabel: Record<string, string> = {
  scheduled: "Scheduled",
  unscheduled: "No schedule",
  unavailable: "Missing component",
  unknown: "Unknown",
  paused: "Paused",
};
function App() {
  const [page, setPage] = useState<"chat" | "factory" | "settings">(() =>
    location.hash === "#settings"
      ? "settings"
      : location.hash === "#factory"
        ? "factory"
        : "chat",
  );
  const [settingsOpened, setSettingsOpened] = useState(
    location.hash === "#settings",
  );
  const [settingsRevision, setSettingsRevision] = useState(0),
    [chatVersion, setChatVersion] = useState(0),
    [settingsDirty, setSettingsDirty] = useState(false);
  useEffect(() => {
    if (page === "settings") setSettingsOpened(true);
  }, [page]);
  useEffect(() => {
    const update = () => {
      if (location.hash === "#settings") setPage("settings");
      else if (location.hash === "#factory") setPage("factory");
      else if (location.hash === "#chat" || !location.hash) setPage("chat");
    };
    window.addEventListener("hashchange", update);
    return () => window.removeEventListener("hashchange", update);
  }, []);
  const [factories, setFactories] = useState<{ id: string; name: string }[]>(
      [],
    ),
    [id, setId] = useState(""),
    [detail, setDetail] = useState<Description>(),
    [observation, setObservation] = useState<Observation>(),
    [error, setError] = useState(""),
    [source, setSource] = useState<Evidence>(),
    [sourceError, setSourceError] = useState(""),
    [sourceLoading, setSourceLoading] = useState(false),
    [tab, setTab] = useState<"workers" | "host" | "changes" | "execution">(
      "workers",
    );
  useEffect(() => {
    let active = true;
    const refresh = () =>
      api("factories")
        .then((list) => {
          if (active) {
            setFactories(list);
            setId((current) =>
              list.some((f: { id: string }) => f.id === current)
                ? current
                : list[0]?.id || "",
            );
          }
        })
        .catch((e) => {
          if (active) setError(e.message);
        });
    void refresh();
    const t = setInterval(refresh, 10000);
    return () => {
      active = false;
      clearInterval(t);
    };
  }, []);
  useEffect(() => {
    setObservation(undefined);
    setDetail(undefined);
    setSource(undefined);
    setSourceError("");
    if (!id) return;
    let active = true;
    const refresh = () =>
      Promise.all([
        api("factories/" + id),
        api("factories/" + id + "/observations"),
      ])
        .then(([d, o]) => {
          if (active) {
            setDetail(d);
            setObservation(o);
            setError("");
          }
        })
        .catch((e) => {
          if (active) setError(e.message);
        });
    void refresh();
    const t = setInterval(refresh, 10000);
    return () => {
      active = false;
      clearInterval(t);
    };
  }, [id, settingsRevision]);
  useEffect(() => {
    if (page === "factory" && (source || sourceError))
      document
        .querySelector('[aria-label="Source inspector"]')
        ?.scrollIntoView({ behavior: "smooth", block: "start" });
  }, [page, source, sourceError]);
  const show = async (evidenceId: string) => {
    setPage("factory");
    setTab("workers");
    location.hash = "factory";
    setSource(undefined);
    setSourceError("");
    setSourceLoading(true);
    try {
      setSource(
        await api(
          "factories/" + id + "/evidence/" + encodeURIComponent(evidenceId),
        ),
      );
    } catch {
      setSourceError(
        "This source is missing, inaccessible, or outside the approved source policy.",
      );
    } finally {
      setSourceLoading(false);
    }
  };
  const unavailable =
    observation?.workers.filter((w) => w.status === "unavailable").length ?? 0;
  return (
    <div className="app-shell" data-color-scheme="graphite">
      <a className="skip-link" href="#content">
        Skip to content
      </a>
      <nav className="sidebar" aria-label="Main navigation">
        <a className="brand" href="#chat">
          <span className="brand-mark">◈</span>millwright
          <span className="brand-dot">.</span>
        </a>
        <div className="factory-picker">
          <label className="nav-label" htmlFor="factory-picker">
            YOUR FACTORY
          </label>
          <select
            id="factory-picker"
            value={id}
            onChange={(e) => {
              if (settingsDirty && !window.confirm("Discard unsaved settings?"))
                return;
              setId(e.target.value);
            }}
          >
            {!factories.length && <option value="">No factories yet</option>}
            {factories.map((f) => (
              <option key={f.id} value={f.id}>
                {f.name}
              </option>
            ))}
          </select>
          <NewFactory
            onCreated={async (factoryId) => {
              setFactories(await api("factories"));
              setId(factoryId);
              location.hash = "chat";
              setPage("chat");
            }}
          />
        </div>
        <div className="nav-links">
          <a href="#chat" aria-current={page === "chat" ? "page" : undefined}>
            <span>◌</span>Agent chat<span className="nav-key">01</span>
          </a>
          <a
            href="#factory"
            aria-current={page === "factory" ? "page" : undefined}
          >
            <span>▦</span>Factory definition<span className="nav-key">02</span>
          </a>
          <a
            href="#settings"
            aria-current={page === "settings" ? "page" : undefined}
          >
            <span>⚙</span>Settings<span className="nav-key">03</span>
          </a>
        </div>
      </nav>
      <main className="workspace" id="content">
        <div className="chat-page" hidden={page !== "chat"}>
          {error && (
            <p className="notice error" role="alert">
              {error}
            </p>
          )}
          <Chat
            key={id + ":" + chatVersion}
            factoryId={id}
            configured={!!detail?.agent?.model}
            ready={!!id && detail?.id === id}
            show={show}
            writeEnabled={!!detail?.capabilities?.writeSources}
          />
        </div>
        <div hidden={page !== "settings"}>
          {settingsOpened && (
            <AgentSettingsPage
              factoryId={id}
              onDirtyChange={setSettingsDirty}
              onSaved={() => setSettingsRevision((v) => v + 1)}
              onNewChat={() => {
                setChatVersion((v) => v + 1);
                setPage("chat");
                location.hash = "chat";
              }}
            />
          )}
        </div>
        <div className="definition-page" hidden={page !== "factory"}>
          <section className="factory">
            <div className="eyebrow">
              WORKSPACE / {detail?.hostId || "LOCAL"}
            </div>
            <h1>
              {detail?.name || "Your factories"}
              <span className="title-dot">.</span>
            </h1>
            <p className="muted subtitle">
              Workers, source files, schedules, and connections.
            </p>
            {error && (
              <div className="notice error" role="alert">
                {error} · Previous observations may be stale.
              </div>
            )}
            <div className="control-banner">
              <span className="control-icon">⌘</span>
              <div>
                <strong>
                  {detail?.capabilities?.writeSources
                    ? "Agent write access enabled"
                    : "Observation mode"}
                </strong>
                <p>
                  {detail?.capabilities?.writeSources
                    ? "The agent has file and shell access as the host user. Changes can affect live execution. Helper recovery records do not cover every shell or file operation."
                    : "Factory changes are disabled for this session."}
                </p>
              </div>
              <button onClick={() => setTab("changes")}>View changes →</button>
            </div>
            <div className="metrics">
              <div>
                <strong>{observation?.workers.length ?? "—"}</strong>
                <span>Registered workers</span>
              </div>
              <div>
                <strong>{observation ? unavailable : "—"}</strong>
                <span>Unavailable workers</span>
              </div>
              <div>
                <strong>{observation?.services?.length ?? "—"}</strong>
                <span>Active services*</span>
              </div>
              <div>
                <strong className="time">
                  {observation
                    ? new Date(observation.sampledAt).toLocaleTimeString()
                    : "Waiting…"}
                </strong>
                <span>Last observed · refreshes every 10s</span>
              </div>
            </div>
            <div className="tabs" role="tablist" aria-label="Factory views">
              <button
                role="tab"
                aria-selected={tab === "workers"}
                onClick={() => setTab("workers")}
              >
                Workers <span>{observation?.workers.length ?? 0}</span>
              </button>
              <button
                role="tab"
                aria-selected={tab === "host"}
                onClick={() => setTab("host")}
              >
                Host & connections
              </button>
              <button
                role="tab"
                aria-selected={tab === "changes"}
                onClick={() => setTab("changes")}
              >
                Changes
              </button>
              <button
                role="tab"
                aria-selected={tab === "execution"}
                onClick={() => setTab("execution")}
              >
                Execution
              </button>
            </div>
            {!id ? (
              <div className="empty">
                <h2>No factories registered.</h2>
                <p>
                  Add a factory and its workers to your local registration file.
                </p>
              </div>
            ) : !observation ? (
              <div className="empty" role="status">
                Reading your factory configuration…
              </div>
            ) : tab === "workers" ? (
              <>
                {!observation.workers.length && (
                  <div className="empty">
                    <h2>No workers registered.</h2>
                    <p>
                      {detail?.capabilities?.createWorkers
                        ? "Ask the agent to create a worker with a script and skills. It will remain unscheduled until you request activation."
                        : "Add workers to the registration file. The inventory refreshes automatically."}
                    </p>
                  </div>
                )}
                <div className="cards">
                  {observation.workers.map((w) => (
                    <article className={"worker-card " + w.status} key={w.id}>
                      <div className="row">
                        <span className="worker-icon">⌘</span>
                        <span className={"badge " + w.status}>
                          {statusLabel[w.status]}
                        </span>
                      </div>
                      <h2>{w.name}</h2>
                      <p className="worker-purpose">{w.purpose}</p>
                      <p className="stamp">
                        {w.scriptSource?.mode === "linked"
                          ? "↗ Linked script · " +
                            (w.scriptSource.access === "read-write"
                              ? "shared write access"
                              : "read-only")
                          : w.scriptSource?.mode === "owned"
                            ? "◈ Workspace-owned script"
                            : "External registered script"}
                      </p>
                      <dl>
                        <dt>Schedule</dt>
                        <dd>
                          {w.schedule === null
                            ? "Unavailable"
                            : w.schedule.length
                              ? w.schedule.join(", ")
                              : "Not installed"}
                        </dd>
                        <dt>Script</dt>
                        <dd
                          className={
                            w.scriptStatus !== "available" ? "error" : ""
                          }
                        >
                          {w.scriptStatus}
                        </dd>
                        <dt>Skill files</dt>
                        <dd>
                          {
                            w.skills.filter((s) => s.status === "available")
                              .length
                          }{" "}
                          / {w.skills.length} available
                        </dd>
                        {w.flags.map((flag) => (
                          <React.Fragment key={flag.id}>
                            <dt>{flag.name}</dt>
                            <dd>
                              {flag.enabled === null
                                ? "Unknown"
                                : flag.enabled
                                  ? "Enabled"
                                  : "Disabled"}
                            </dd>
                          </React.Fragment>
                        ))}
                      </dl>
                      <div className="source-actions">
                        <button
                          disabled={w.scriptStatus !== "available"}
                          onClick={() => show(w.id + ":script")}
                        >
                          Script ↗
                        </button>
                        {w.skills.map((s) => (
                          <button
                            title={s.path}
                            key={s.id}
                            disabled={s.status !== "available"}
                            onClick={() => show(w.id + ":skill:" + s.id)}
                          >
                            {s.name} ↗{" "}
                            {s.source?.mode === "linked"
                              ? "· linked " +
                                (s.source.access === "read-write"
                                  ? "(writable)"
                                  : "(read-only)")
                              : ""}
                            {s.status !== "available" ? " · " + s.status : ""}
                          </button>
                        ))}
                      </div>
                      <details>
                        <summary>Execution details</summary>
                        <p className="path">{w.script}</p>
                        <p className="muted">
                          {w.notes ||
                            "No additional execution notes registered."}
                        </p>
                        <p className="muted">
                          Delivery entries: {w.queueEntries ?? "unknown"} ·
                          Quarantined: {w.quarantinedInputs ?? "unknown"}
                        </p>
                      </details>
                    </article>
                  ))}
                </div>
                <p className="stamp">
                  Inventory comes from registration. Missing files stay visible
                  as broken components—not healthy workers.
                </p>
              </>
            ) : tab === "execution" ? (
              <Execution
                key={id}
                factoryId={id}
                writable={!!detail?.capabilities?.writeSources}
              />
            ) : tab === "changes" ? (
              <Activity key={id} factoryId={id} />
            ) : (
              <article>
                <h2>Execution host</h2>
                <p className="muted">{detail?.notes}</p>
                {detail?.workingDirectory && (
                  <>
                    <h3>Agent working directory</h3>
                    <p className="path">{detail.workingDirectory}</p>
                  </>
                )}
                {detail?.workspace && (
                  <>
                    <h3>Factory workspace</h3>
                    <p className="path">{detail.workspace}</p>
                  </>
                )}
                <h3>Active services</h3>
                <pre>
                  {observation.services === null
                    ? "Observation unavailable"
                    : observation.services.join("\n") ||
                      "No matching services observed"}
                </pre>
                <p className="muted">* {observation.note}</p>
                <h3>Declared connections</h3>
                <div className="connections">
                  {detail?.connections.map((x) => (
                    <div key={x}>↗ {x}</div>
                  ))}
                </div>
              </article>
            )}
            {observation?.errors.map((e) => (
              <p className="notice error" key={e}>
                {e}
              </p>
            ))}
            {(source || sourceLoading || sourceError) && (
              <section className="source-view" aria-label="Source inspector">
                <div className="row">
                  <h2>{source?.name || "Source inspector"}</h2>
                  <button
                    aria-label="Close source inspector"
                    onClick={() => {
                      setSource(undefined);
                      setSourceError("");
                      setSourceLoading(false);
                    }}
                  >
                    Close ×
                  </button>
                </div>
                {sourceLoading ? (
                  <p role="status">Loading source…</p>
                ) : sourceError ? (
                  <p className="error" role="alert">
                    {sourceError}
                  </p>
                ) : (
                  source && (
                    <>
                      <p className="path">{source.path}</p>
                      <p className="stamp">
                        {source.policy?.mode || "Registered"} ·{" "}
                        {source.writable
                          ? "Helper: writable"
                          : "Helper: read-only"}
                        {source.policy?.mode === "linked"
                          ? " · Shared external source"
                          : ""}
                      </p>
                      {source.resolvedTarget !== source.path && (
                        <p className="path">
                          Approved target → {source.resolvedTarget}
                        </p>
                      )}
                      <p className="stamp">
                        SHA256 {source.fingerprint.slice(0, 16)} ·{" "}
                        {source.sampledAt}
                      </p>
                      <pre>{source.excerpt}</pre>
                      {source.truncated && (
                        <p className="stamp">
                          Excerpt truncated at 20,000 characters.
                        </p>
                      )}
                    </>
                  )
                )}
              </section>
            )}
          </section>
        </div>
      </main>
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
