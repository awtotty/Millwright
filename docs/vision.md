# Millwright vision

## Purpose

Millwright is a useful library for delegating automation setup and operation to
agents. A request can start as simply as:

> Run this job in this folder on a schedule.

The library should help the agent build the appropriate machinery effectively
the first time, rather than make the operator discover every operational pitfall
through repeated corrections. It should be equally useful for asking questions
about existing factories and adding workers as requirements grow.

## Governing constraint: stay slim

Millwright should always be the slimmest useful tool for setting up and maintaining
automations and factories. It is not committed to a rigid protocol, an opinionated
framework, or a comprehensive catalog. Skills, recipes, specs and tests are means,
not a checklist of architecture to build.

Start with the concrete task and the tools already available. Introduce shared
abstractions only when demonstrated needs justify their cost; simplify or remove
them when they stop helping. Do not require an automation to adopt Millwright
machinery merely to benefit from its guidance.

## Conventions, not a framework

Slim does not mean ad hoc. Favor a few documented conventions that let another
agent discover a factory, find its sources, understand its environment, inspect
evidence and apply supported controls without reconstructing the setup from scratch.

Use a recognizable operating map such as `FACTORY.md` for worker entry points,
repo-specific instructions, execution targets, schedules/timezones, state/log
locations, authority and inspection/change/recovery procedures. Reuse those
concepts across Linux, macOS and hosted runners; bind them to native mechanisms
such as cron, launchd or a hosted job service. Do not require identical directory
structures, commands or capabilities on every platform.

Existing factories can participate by documenting explicit bindings, without
relocating their sources or adopting a new runtime. Defaults should make new
setups easy and exceptions discoverable. Test platform recipes before claiming
support; the intent is a portable agent experience, not an unverified universal
execution guarantee.

## What the library provides

- **Skills:** the agent's entry point for discovery, creation, inspection, changes
  and recovery.
- **Practical recipes:** concrete setup and operating procedures for particular
  hosts, schedulers, connectors and automation patterns.
- **Behavioral specifications:** precise requirements where ambiguity matters,
  such as work ownership, interruption recovery and verified outcomes.
- **Tests and scenarios:** regression knowledge that can be applied to generated
  implementations, including adverse conditions and integration checks.
- **Examples:** working arrangements with explicit assumptions and limitations.

Inspired by specification-and-test libraries such as
[whenwords](https://mikeharder.github.io/whenwords-js/), Millwright supplies guidance
and behavioral expectations rather than a mandatory automation implementation.
Generation targets can use different languages, connectors and execution systems.
Installer and verification helpers are fine; they must not become a required
factory runtime or a new workflow language.

## Create and extend automations

The agent should:

1. Understand the job, source of work, permitted effects and success criteria.
2. Inspect the environment and choose the simplest suitable machinery.
3. Resolve consequential missing decisions, including identity and explicit model
   selection, rather than ask for every implementation detail.
4. Generate ordinary, editable scripts, worker instructions and operating docs.
5. Add safeguards proportional to the job: unattended authentication, overlap
   prevention, duplicate/stale inputs, deadlines, resource limits, logs, outcome
   verification, failure visibility and recovery.
6. Test using disposable state and read-only previews, then separately obtain
   deployment/activation approval and verify the actual installation.

Adding a worker requires inspecting the existing factory's shared resources,
locks, capacity, credentials, schedules and state first. Individually reasonable
workers must not conflict when composed. A small read-only daily check should
not inherit all the machinery of a coordinated engineering factory.

Linux cron/systemd, macOS launchd and cloud schedulers/workers are possible host
recipes, not mandatory implementations or claims of tested support today.
Unsupported capabilities must be disclosed or block a required guarantee, never
be silently mocked away. There is no universal exactly-once promise across
arbitrary external systems.

## Understand existing factories

An operator should be able to ask:

- What factories and workers exist, and what do they do?
- What is scheduled next and what is running now?
- Why did this input launch, skip, fail or remain waiting?
- What can the factory access or change?
- How do I pause it, recover it or remove it?

Known discovery locations and an operating map such as `FACTORY.md` lead the
agent to actual source, installed schedules, processes, state and logs. Explicit
links describe installations or repo-specific skills located elsewhere.

Answers distinguish configured, observed, inferred and unknown, and cite evidence
with observation time. A written schedule is not proof it is installed; a lock
filename is not proof of an owner; an agent's success report is not proof of an
external effect. Asking for information must not start jobs, retry failures or
change configuration.

## Trust and ownership

Existing tools retain business state: Linear/GitHub for engineering, or Trello,
Drive and email for document follow-ups. Millwright is not a second issue tracker
or human-input inbox. Local records serve execution, deduplication and recovery.

Credentials stay outside portable factory sources. Repo-specific worker skills
and policies may stay in their repositories. Generated implementations belong to
the operator and must be understandable without a Millwright service.

Instructions are not permission enforcement. Editing, testing, activation,
publication and production operations have distinct authority boundaries.
Tests with fake connectors do not prove live resource enforcement or recovery.
Specifications should state assumptions and distinguish pass, fail and unverified
requirements. The working FML factory is reference evidence, not the definition
of correctness or an implementation everyone must adopt.

## Current state and next proof

The [current skill pack](../skills/README.md) provides general setup/inspection
instructions, filesystem conventions, a documentation template and an engineering
reference description. Its tests cover packaging and installation only. It does
not yet bundle a runnable reference or neutral automation conformance cases.

Supervised fresh-agent trials have exercised this Linux installation:

- Discovery and read-only inspection of FML through the installed skill and
  operating map. The agent supplied Linux commands from general knowledge;
  the gap informed an optional inspection recipe.
- Creation, inspection, v1-to-v2 modification and removal of a disposable cron
  timestamp job, with real scheduled effects observed and the original crontab
  restored byte-for-byte. Setup mechanics were largely agent-supplied; those
  informed a small optional cron recipe.
- A repeat using the new recipes created worker A, then added worker B sharing a
  SQLite counter. Real cron updates from both were observed; five disposable
  tests included 100 concurrent updates via independent connections without loss,
  expiry and lock contention. The agent reported less guessing, and only a small
  wording fix was needed. Both owned schedules were removed and original crontab
  bytes verified; the supervisor reviewed evidence and removed the workspace.
- With the export/import guide, a fresh exporter wrote a one-file FML brief from
  read-only source inspection. A separate fresh recipient used only that brief,
  shared repo policies and one hypothetical teammate interview to settle a concrete
  inactive plan, including a different destination checkout. Isolation was assumed.
  Source scripts and runtime state were not copied, and no destination implementation,
  connector health check, executable test or activation was performed. The trial
  exposed a stale example implying source export was mandatory; that was corrected.

These are one-host usability results with explicit supervisor safety boundaries,
not proof of cross-platform support or generated-factory reliability. Automated
repository tests still cover packaging/installation only.

Next, use the pack for actual automation requests and improve concrete gaps.
Add a tested macOS or cloud recipe when an actual target is available, rather
than grow a speculative platform catalog. Extract portable behavioral specs and
adverse-event tests as practical cases justify them, not as a prerequisite
universal framework. The test of value is less corrective work and more dependable
automation than an agent using ordinary instructions alone.

The web prototype has been removed. Web/hosted products are deferred; they are
not prerequisites for using the library. See [decisions](decisions.md).
