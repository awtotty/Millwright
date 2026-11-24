import { useRef, useState } from "react";
export function NewFactory({ onCreated }: { onCreated: (id: string) => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [id, setId] = useState(""),
    [name, setName] = useState(""),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false);
  return (
    <>
      <button
        onClick={() => {
          setError("");
          dialog.current?.showModal();
        }}
      >
        ＋ New factory
      </button>
      <dialog ref={dialog} className="new-factory">
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            try {
              const r = await fetch("/api/factories", {
                method: "POST",
                headers: { "content-type": "application/json" },
                body: JSON.stringify({ id, name }),
              });
              const data = await r.json();
              if (!r.ok) throw Error(data.error);
              dialog.current?.close();
              onCreated(id);
              setId("");
              setName("");
            } catch (e) {
              setError((e as Error).message);
            } finally {
              setBusy(false);
            }
          }}
        >
          <div className="row">
            <h2>Create a local factory</h2>
            <button
              type="button"
              aria-label="Close"
              onClick={() => dialog.current?.close()}
            >
              ×
            </button>
          </div>
          <p className="muted">
            A private workspace for scripts and skills. Nothing runs until you
            configure a schedule.
          </p>
          <label>
            Name
            <input
              required
              maxLength={100}
              value={name}
              onChange={(e) => setName(e.target.value)}
              autoFocus
            />
          </label>
          <label>
            Factory ID
            <input
              required
              pattern="[a-z0-9-]+"
              maxLength={64}
              placeholder="permit-followups"
              value={id}
              onChange={(e) => setId(e.target.value)}
            />
          </label>
          <p className="stamp">
            Creates factory.json, scripts/ and skills/ under your local
            Millwright data directory.
          </p>
          {error && (
            <p role="alert" className="error">
              {error}
            </p>
          )}
          <button disabled={busy}>
            {busy ? "Creating…" : "Create workspace →"}
          </button>
        </form>
      </dialog>
    </>
  );
}
