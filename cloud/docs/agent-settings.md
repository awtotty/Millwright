# Control-plane agent settings

Open **Settings** in navigation before starting a chat. No model is selected by
default. Availability order never selects a model, and unavailable selections do
not fall back to another model.

## Configuration

- App defaults, with optional complete per-factory overrides. Removing an override
  restores inheritance; overrides do not silently pick up later default changes.
- Explicit provider/model selected from Pi's currently available chat models.
- Supported reasoning levels, using Pi's capability definitions. Unsupported
  reasoning is rejected, not silently clamped.
- Authentication type shown as subscription, OAuth or configured API credentials.
  Sign in through Pi `/login`; no tokens or keys are returned to the UI.
- Inspect-only or direct factory control, response detail and extra instructions.
- Time limit (10–600 seconds), tool-call limit (1–50), streamed text limit
  (1,000–100,000 characters) and model request retries (0–2, off by default).

Full local control includes standard Pi file/shell tools running as the host
user, without an OS sandbox. The working directory is context, not a permission
boundary. Inspect-only mode exposes only factory inspection helpers. Additional
instructions are preferences, not security controls. Tool budgets are checked
before implementations run, including the general file/shell primitives.
Retries do not grant authority to repeat mutations; conflicts and recovery rules
remain in force. The text limit is not a token/cost cap or a subscription quota.

## Session behavior

Settings are snapshotted when a conversation is created. Saving does not change
an active model, reasoning level, permissions or limits. The chat header shows the
actual model, reasoning and write mode for that conversation.

After saving, use **Start new chat with saved settings** to end the current chat
and use the new configuration. Inspection mode is not immediate revocation for
already-running direct-control sessions. Stop/reset those sessions explicitly;
committed or already-in-progress writes are not automatically undone.

The web app blocks sending an initial message until a model is configured. An
expired login, unavailable model or unsupported reasoning setting produces an
error without model substitution. Configuration and model listing do not make
inference requests.

## Storage and precedence

Settings are stored privately at `~/.config/millwright/agent.json` (0600), outside
the repository. `MILLWRIGHT_SETTINGS` overrides that path for testing. Saves use
revision checks and atomic replacement. Concurrent external editors still require
coordination; no cross-process compare-and-swap is available.

Precedence:

1. `MILLWRIGHT_PROVIDER` **and** `MILLWRIGHT_MODEL` together override the selected
   model. A partial pair is an error, never a request to choose any model.
2. `MILLWRIGHT_READ_ONLY=1` forces inspection mode.
3. Saved per-factory override, if present.
4. Saved app defaults.

Effective settings show their origin in the UI. Remove environment overrides and
restart to use the saved values for those fields. Pi credentials remain in the
existing credential store (or `MILLWRIGHT_AUTH_PATH`), never in this settings file.
Do not put API keys or other secrets in additional instructions.

Factory workers, crons and their models are not modified by these settings.
Browser/model tests use fixtures; storage tests use disposable files. No live
factory or model selection has been changed during implementation.
