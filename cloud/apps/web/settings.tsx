import { useEffect, useState } from "react";
import { api } from "./api";
import type { AgentConfig } from "../server/settings";
import type { CatalogModel } from "../server/models";
export function AgentSettingsPage({
  factoryId,
  onSaved,
  onNewChat,
  onDirtyChange,
}: {
  factoryId: string;
  onSaved: () => void;
  onNewChat: () => void;
  onDirtyChange: (dirty: boolean) => void;
}) {
  const [scope, setScope] = useState<"defaults" | "factory">("defaults"),
    [data, setData] = useState<any>(),
    [models, setModels] = useState<CatalogModel[]>([]),
    [draft, setDraft] = useState<AgentConfig>(),
    [inherit, setInherit] = useState(false),
    [search, setSearch] = useState(""),
    [error, setError] = useState(""),
    [notice, setNotice] = useState(""),
    [busy, setBusy] = useState(false),
    [dirty, setDirty] = useState(false);
  useEffect(() => {
    onDirtyChange(dirty);
  }, [dirty, onDirtyChange]);
  const load = async () => {
    const [settings, catalog] = await Promise.all([
      api(
        "agent-settings" +
          (scope === "factory" && factoryId
            ? "?factoryId=" + encodeURIComponent(factoryId)
            : ""),
      ),
      api("models"),
    ]);
    setData(settings);
    setModels(catalog);
    setDraft(
      structuredClone(
        scope === "factory"
          ? Object.hasOwn(settings.data.overrides, factoryId)
            ? settings.data.overrides[factoryId]
            : settings.data.defaults
          : settings.data.defaults,
      ),
    );
    setInherit(
      scope === "factory" && !Object.hasOwn(settings.data.overrides, factoryId),
    );
    setDirty(false);
  };
  useEffect(() => {
    let active = true;
    setData(undefined);
    setError("");
    setNotice("");
    void Promise.all([
      api(
        "agent-settings" +
          (scope === "factory" && factoryId
            ? "?factoryId=" + encodeURIComponent(factoryId)
            : ""),
      ),
      api("models"),
    ])
      .then(([settings, catalog]) => {
        if (!active) return;
        setData(settings);
        setModels(catalog);
        setDraft(
          structuredClone(
            scope === "factory"
              ? Object.hasOwn(settings.data.overrides, factoryId)
                ? settings.data.overrides[factoryId]
                : settings.data.defaults
              : settings.data.defaults,
          ),
        );
        setInherit(
          scope === "factory" &&
            !Object.hasOwn(settings.data.overrides, factoryId),
        );
        setDirty(false);
      })
      .catch((e) => {
        if (active) setError(e.message);
      });
    return () => {
      active = false;
    };
  }, [scope, factoryId]);
  useEffect(() => {
    const warn = (e: BeforeUnloadEvent) => {
      if (dirty) e.preventDefault();
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);
  const update = <K extends keyof AgentConfig>(
    key: K,
    value: AgentConfig[K],
  ) => {
    setDraft((d) => (d ? { ...d, [key]: value } : d));
    setDirty(true);
    setNotice("");
  };
  const save = async () => {
    if (!draft || !data) return;
    const invalid = document.querySelector(
      ".settings-page input:invalid",
    ) as HTMLInputElement | null;
    if (invalid) {
      invalid.reportValidity();
      return;
    }
    setBusy(true);
    setError("");
    try {
      await api("agent-settings", {
        method: "PUT",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          factoryId: scope === "factory" ? factoryId : null,
          config: scope === "factory" && inherit ? null : draft,
          revision: data.revision,
        }),
      });
      await load();
      onSaved();
      setNotice("Saved. Existing chats keep their current settings.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const model = draft?.model
    ? models.find(
        (m) => m.provider === draft.model!.provider && m.id === draft.model!.id,
      )
    : undefined;
  const filtered = models.filter((m) =>
    (m.provider + " " + m.id + " " + m.name)
      .toLowerCase()
      .includes(search.toLowerCase()),
  );
  const disabled = busy || (scope === "factory" && inherit);
  return (
    <section className="settings-page">
      <div className="eyebrow">CONTROL PLANE</div>
      <h1>Agent settings</h1>
      <p className="muted">
        Applies to the control-plane agent, not factory workers. Changes take
        effect in new chats.
      </p>
      <div className="settings-scope">
        <label>
          Scope
          <select
            value={scope}
            onChange={(e) => {
              if (dirty && !window.confirm("Discard unsaved settings?")) return;
              setScope(e.target.value as typeof scope);
            }}
          >
            <option value="defaults">App defaults</option>
            <option value="factory" disabled={!factoryId}>
              Selected factory
            </option>
          </select>
        </label>
        {scope === "factory" && (
          <label>
            <input
              type="checkbox"
              checked={inherit}
              onChange={(e) => {
                setInherit(e.target.checked);
                setDirty(true);
              }}
            />{" "}
            Use app defaults
          </label>
        )}
      </div>
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      {notice && (
        <p className="notice" role="status">
          {notice}
        </p>
      )}
      {!data || !draft ? (
        <p>Loading settings…</p>
      ) : (
        <>
          <article className="effective-settings">
            <h2>Effective configuration</h2>
            <dl>
              <dt>Model</dt>
              <dd>
                {data.config.model
                  ? data.config.model.provider + "/" + data.config.model.id
                  : "Not configured"}{" "}
                <small>({data.sources.model})</small>
              </dd>
              <dt>Write access</dt>
              <dd>
                {data.config.writeMode}{" "}
                <small>({data.sources.writeMode})</small>
              </dd>
              <dt>Other settings</dt>
              <dd>{data.sources.behavior}</dd>
            </dl>
            {(data.sources.model === "environment" ||
              data.sources.writeMode === "environment") && (
              <p className="stamp">
                Environment overrides saved settings. Remove the environment
                override and restart to use saved values.
              </p>
            )}
            <p className="path">{data.path}</p>
          </article>
          <fieldset disabled={disabled}>
            <legend>Model</legend>
            <p className="muted">
              No model is selected automatically. Unavailable models cause an
              error; no fallback is used.
            </p>
            <label>
              Search models
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Provider or model name"
              />
            </label>
            <label>
              Provider / model
              <select
                value={
                  draft.model ? draft.model.provider + "/" + draft.model.id : ""
                }
                onChange={(e) => {
                  const chosen = models.find(
                    (m) => m.provider + "/" + m.id === e.target.value,
                  );
                  update(
                    "model",
                    chosen
                      ? { provider: chosen.provider, id: chosen.id }
                      : null,
                  );
                  if (chosen && !chosen.thinking.includes(draft.thinking))
                    update(
                      "thinking",
                      chosen.thinking[0] as AgentConfig["thinking"],
                    );
                }}
              >
                <option value="">Not configured</option>
                {draft.model &&
                  !filtered.some(
                    (m) =>
                      m.provider === draft.model!.provider &&
                      m.id === draft.model!.id,
                  ) && (
                    <option value={draft.model.provider + "/" + draft.model.id}>
                      {draft.model.provider}/{draft.model.id}
                      {model ? "" : " (unavailable)"}
                    </option>
                  )}
                {filtered.map((m) => (
                  <option
                    key={m.provider + "/" + m.id}
                    value={m.provider + "/" + m.id}
                  >
                    {m.provider} / {m.name} [{m.id}]
                  </option>
                ))}
              </select>
            </label>
            <p className="stamp">
              Authentication:{" "}
              {model?.authentication || "No available model selected"}. Manage
              sign-in through Pi /login. Credentials are never shown here.
            </p>
            <label>
              Reasoning effort
              <select
                disabled={!model}
                value={draft.thinking}
                onChange={(e) =>
                  update("thinking", e.target.value as AgentConfig["thinking"])
                }
              >
                {(model?.thinking || ["off"]).map((level) => (
                  <option key={level} value={level}>
                    {level}
                  </option>
                ))}
              </select>
            </label>
          </fieldset>
          <fieldset disabled={disabled}>
            <legend>Behavior and permissions</legend>
            <label>
              Factory write access
              <select
                value={draft.writeMode}
                onChange={(e) =>
                  update(
                    "writeMode",
                    e.target.value as AgentConfig["writeMode"],
                  )
                }
              >
                <option value="inspect">Inspect only</option>
                <option value="direct">Full local control (host user)</option>
              </select>
            </label>
            <p className="stamp">
              Inspect only exposes factory inspection helpers. Full local
              control adds Pi file tools and shell access to inspect logs, edit
              files, run tests, and manage worker processes and schedules. These
              run with the server's host-user permissions—not in a sandbox. The
              working directory is context, not a filesystem boundary. Generic
              operations bypass helper-only path/link checks and do not
              automatically create recovery copies or change receipts.
            </p>
            <label>
              Response detail
              <select
                value={draft.verbosity}
                onChange={(e) =>
                  update(
                    "verbosity",
                    e.target.value as AgentConfig["verbosity"],
                  )
                }
              >
                {["concise", "normal", "detailed"].map((v) => (
                  <option key={v}>{v}</option>
                ))}
              </select>
            </label>
            <label>
              Additional instructions
              <textarea
                maxLength={8000}
                value={draft.instructions}
                onChange={(e) => update("instructions", e.target.value)}
                placeholder="Optional preferences for this agent"
              />
            </label>
          </fieldset>
          <fieldset disabled={disabled}>
            <legend>Request limits</legend>
            <div className="limits-grid">
              {(
                [
                  {
                    key: "maxSeconds",
                    label: "Time limit (seconds)",
                    min: 10,
                    max: 600,
                  },
                  {
                    key: "maxToolCalls",
                    label: "Tool calls per turn",
                    min: 1,
                    max: 50,
                  },
                  {
                    key: "maxOutputChars",
                    label: "Streamed output (characters)",
                    min: 1000,
                    max: 100000,
                  },
                  {
                    key: "retries",
                    label: "Model request retries",
                    min: 0,
                    max: 2,
                  },
                ] as const
              ).map((field) => (
                <label key={field.key}>
                  {field.label}
                  <input
                    type="number"
                    min={field.min}
                    max={field.max}
                    step={1}
                    required
                    value={draft[field.key]}
                    onChange={(e) => update(field.key, Number(e.target.value))}
                  />
                </label>
              ))}
            </div>
            <p className="stamp">
              Retries are off by default. Completed writes are not rolled back
              when a request stops or fails.
            </p>
          </fieldset>
          <div className="settings-actions">
            <button
              className="send-button"
              disabled={busy || !dirty}
              onClick={() => void save()}
            >
              {busy ? "Saving…" : "Save settings"}
            </button>
            <button disabled={busy || dirty || !factoryId} onClick={onNewChat}>
              Start new chat with saved settings
            </button>
            {dirty && <span className="stamp">Unsaved changes</span>}
          </div>
        </>
      )}
    </section>
  );
}
