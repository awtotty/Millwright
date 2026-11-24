import { useEffect, useState, useMemo, useRef, lazy, Suspense } from "react";
import { useChat } from "@ai-sdk/react";
import { DefaultChatTransport } from "ai";
import { api } from "./api";
import type { AgentConfig } from "../server/settings";
const MessageText = lazy(() =>
  import("./message").then((m) => ({ default: m.MessageText })),
);
export function Chat({
  factoryId,
  show,
  writeEnabled,
  ready,
  configured,
}: {
  factoryId: string;
  show: (id: string) => void;
  writeEnabled: boolean;
  ready: boolean;
  configured: boolean;
}) {
  const [conversation, setConversation] = useState<{
      id: string;
      model: string;
      config?: AgentConfig;
      workingDirectory?: string;
      tools?: string[];
    }>(),
    [draft, setDraft] = useState(""),
    [first, setFirst] = useState(""),
    [starting, setStarting] = useState(false),
    [error, setError] = useState("");
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);
  useEffect(
    () => () => {
      if (conversation)
        void api("conversations/" + conversation.id, {
          method: "DELETE",
        }).catch(() => {});
    },
    [conversation],
  );
  const start = async () => {
    if (!draft.trim() || starting || !factoryId || !ready || !configured)
      return;
    setStarting(true);
    setError("");
    try {
      const result = await api("factories/" + factoryId + "/conversations", {
        method: "POST",
      });
      if (!alive.current) {
        void api("conversations/" + result.id, { method: "DELETE" }).catch(
          () => {},
        );
        return;
      }
      setFirst(draft);
      setConversation(result);
    } catch (e) {
      if (alive.current) setError((e as Error).message);
    } finally {
      if (alive.current) setStarting(false);
    }
  };
  return (
    <section
      className={
        "agent-chat " + (conversation ? "has-conversation" : "welcome")
      }
      aria-label="Factory agent chat"
    >
      {conversation ? (
        <Conversation
          id={conversation.id}
          model={conversation.model}
          show={show}
          initialPrompt={first}
          config={conversation.config}
          workingDirectory={conversation.workingDirectory}
          tools={conversation.tools}
          reset={() => {
            setConversation(undefined);
            setDraft("");
            setError("");
          }}
        />
      ) : (
        <>
          <div className="welcome-intro">
            <div className="agent-emblem" aria-hidden="true">
              ✳
            </div>
            <h1>Factory chat</h1>
            <p>
              {writeEnabled
                ? "Ask a question or edit scripts, skills, and schedules."
                : "Ask about scripts, skills, and schedules."}
            </p>
          </div>
          {ready && !configured && (
            <p className="notice">
              No model configured.{" "}
              <a href="#settings">Choose a model in Settings</a> to start a
              chat.
            </p>
          )}
          <form
            className="composer initial-composer"
            onSubmit={(e) => {
              e.preventDefault();
              void start();
            }}
          >
            <label className="sr-only" htmlFor="first-message">
              Message your factory agent
            </label>
            <textarea
              id="first-message"
              autoFocus
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              maxLength={8000}
              placeholder={
                factoryId
                  ? "Ask a question or describe a change…"
                  : "Create or select a factory to begin…"
              }
              disabled={starting || !factoryId || !ready || !configured}
              onKeyDown={(e) => {
                if (
                  e.key === "Enter" &&
                  !e.shiftKey &&
                  !e.nativeEvent.isComposing
                ) {
                  e.preventDefault();
                  void start();
                }
              }}
            />
            <div className="row">
              <span className="composer-hint">
                {starting
                  ? "Connecting to your Pi session…"
                  : "Pi agent · your local login"}
              </span>
              <button
                className="send-button"
                disabled={
                  starting ||
                  !factoryId ||
                  !ready ||
                  !configured ||
                  !draft.trim()
                }
              >
                {starting ? "Connecting…" : "Send ↑"}
              </button>
            </div>
          </form>
          <div className="prompt-starters">
            {[
              "List the workers",
              "Show the schedules",
              "Show the registered skills",
            ].map((text, i) => (
              <button
                key={text}
                onClick={() => {
                  setDraft(text);
                  document.getElementById("first-message")?.focus();
                }}
                disabled={starting || !factoryId || !ready || !configured}
              >
                <span>{["◈", "⌕", "↗"][i]}</span>
                {text}
                <span>↗</span>
              </button>
            ))}
          </div>
        </>
      )}
      {error && (
        <p className="notice error" role="alert">
          {error}
        </p>
      )}
      <p className="authority-note">
        {!ready
          ? "Loading factory permissions…"
          : (
                conversation?.config
                  ? conversation.config.writeMode === "direct"
                  : writeEnabled
              )
            ? "Full local control · File and shell tools run as your host user, without a sandbox. Stop does not undo changes or stop launched workers."
            : "Inspect only · No factory changes are enabled."}
      </p>
    </section>
  );
}
function Conversation({
  id,
  model,
  show,
  reset,
  initialPrompt,
  config,
  workingDirectory,
  tools,
}: {
  id: string;
  model: string;
  show: (id: string) => void;
  reset: () => void;
  initialPrompt: string;
  config?: AgentConfig;
  workingDirectory?: string;
  tools?: string[];
}) {
  const [input, setInput] = useState(""),
    [activity, setActivity] = useState("");
  const [toolEvents, setToolEvents] = useState<
    { id: string; tool: string; state: string }[]
  >([]);
  const transport = useMemo(
    () =>
      new DefaultChatTransport({
        api: "/api/conversations/" + id + "/messages",
      }),
    [id],
  );
  const { messages, sendMessage, status, error, stop } = useChat({
    id,
    transport,
    onData: (p) => {
      if (p.type === "data-activity") {
        const event = p.data as { id: string; tool: string; state: string };
        setActivity(event.tool + " · " + (event.state || "running"));
        setToolEvents((events) =>
          [...events.filter((e) => e.id !== event.id), event].slice(-12),
        );
      }
    },
  });
  const sentInitial = useRef(false);
  useEffect(() => {
    if (!sentInitial.current && initialPrompt) {
      sentInitial.current = true;
      void sendMessage({ text: initialPrompt });
    }
  }, [initialPrompt, sendMessage]);
  const busy = status === "submitted" || status === "streaming";
  const endRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    endRef.current?.scrollIntoView({ block: "nearest", behavior: "smooth" });
  }, [messages, status]);

  return (
    <>
      <div className="conversation-header row">
        <small>
          PI / {model}
          {config
            ? " · " +
              config.thinking +
              " reasoning · " +
              config.writeMode +
              " · " +
              config.maxSeconds +
              "s"
            : ""}
        </small>
        <button onClick={reset}>Reset</button>
      </div>
      {workingDirectory && (
        <details className="session-context">
          <summary>Session access</summary>
          <p className="path">Working directory: {workingDirectory}</p>
          <p className="stamp">{tools?.join(", ")}</p>
        </details>
      )}
      <div className="messages" role="log" aria-label="Conversation">
        {!messages.length && (
          <div className="suggestions">
            <p className="stamp">Examples</p>
            {[
              "Explain the registered workers",
              "Are any scripts or skills missing?",
              "How is this factory scheduled?",
              "Which factory components can you change?",
            ].map((text) => (
              <button
                key={text}
                disabled={busy}
                onClick={() => {
                  setActivity("");
                  void sendMessage({ text });
                }}
              >
                {text} ↗
              </button>
            ))}
          </div>
        )}
        {messages.map((m) => (
          <div className={"message " + m.role} key={m.id}>
            <div className="eyebrow">{m.role}</div>
            {m.parts.map((p, i) =>
              p.type === "text" ? (
                <Suspense key={i} fallback={<p>{p.text}</p>}>
                  <MessageText text={p.text} onEvidence={show} />
                </Suspense>
              ) : null,
            )}
          </div>
        ))}
        <div ref={endRef} />
      </div>
      {!!toolEvents.length && (
        <details className="tool-trace">
          <summary>Tool activity · {toolEvents.length} operations</summary>
          {toolEvents.map((e, i) => (
            <div className="row stamp" key={e.id || i}>
              <code>{e.tool}</code>
              <span>{e.state || "running"}</span>
            </div>
          ))}
        </details>
      )}
      {busy && (
        <p className="stamp" role="status">
          {activity ? "Inspecting: " + activity : "Thinking…"}
        </p>
      )}
      {error && <p className="error">{error.message}</p>}
      <form
        className="composer"
        onSubmit={(e) => {
          e.preventDefault();
          if (!busy && input.trim()) {
            void sendMessage({ text: input });
            setInput("");
            setActivity("");
          }
        }}
      >
        <textarea
          aria-label="Message"
          value={input}
          maxLength={8000}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Ask about your factory…"
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              if (!busy && input.trim()) e.currentTarget.form?.requestSubmit();
            }
          }}
        />
        <div className="row">
          <span className="composer-hint">
            Enter to send · Shift + Enter for a new line
          </span>
          <button className="send-button" disabled={busy || !input.trim()}>
            Send ↑
          </button>
          {busy && (
            <button
              type="button"
              onClick={() => {
                void stop();
                void api("conversations/" + id + "/abort", { method: "POST" });
              }}
            >
              Stop
            </button>
          )}
        </div>
      </form>
    </>
  );
}
