# Product vision

## Purpose

Millwright helps people create, understand, and operate small agent factories:
automations that combine ordinary scripts with instructions for agents.

The product is minimal and highly configurable. It should work for people with
different jobs, workflows, and tools without putting their domain concepts into
the platform's core.

## One system, progressive disclosure

An operator can handle most setup conversationally. A technical user can inspect
and edit the underlying files. These are views of the same factory, not separate
simple and developer products.

- **Conversation:** describe the work and ask for changes.
- **Readable configuration:** inspect connections, schedules, instructions, and
  approval rules.
- **Files:** inspect and edit the actual skills, scripts, and tests.

Conversational changes must change the executable files. Direct edits must be
reflected in what the agent and interface describe. Avoid a hidden workflow
definition that can drift from execution.

**The abstraction hides implementation details, not behavior or authority.**

## Small primitives

- **Skill:** instructions for doing a job, including boundaries and handoffs.
- **Worker script:** eligibility checks and bounded agent execution.
- **Connections:** the tools and accounts available to that work.
- **Controls:** scheduling, permissions, resource limits, and human approvals.
- **Activity:** observable execution, outcomes, and requests for attention.

These are product concepts, not a prescribed schema or runtime architecture.
Scripts and scheduling can remain implementation details for nontechnical users.

External tools remain authoritative for business state. Local execution records
may track delivery, deduplication, locks, and failures; Millwright should not
become another issue tracker or project database.

## The experience

**Describe → clarify → demonstrate → approve → operate.**

1. Describe repetitive work in ordinary language.
2. Clarify rules, connections, ambiguity, and permitted actions.
3. Demonstrate behavior on concrete items without making external changes.
4. Approve the behavior and explicitly activate the automation.
5. Operate through a clear, visually pleasant status and attention interface.

A useful interface answers:

- What will this do, and what can it access or change?
- What is running, waiting, or failing?
- Why was an item picked up—or skipped?
- What needs my attention?
- What changed, and can I undo it?

A run should have a readable explanation and links to its source work, agent
session, and logs. Start with these questions, not a workflow graph editor.

## Two grounding examples

### Engineering

An existing factory uses two skills and three scheduled scripts:

- Build: pick up Ready tickets and implement or resume work.
- Review: review eligible PRs and explicit re-review requests.
- Repair: respond to review findings and required CI failures.

Linear and GitHub own the work's state. When an agent needs clarification, it
records a question and hands the ticket to Needs Human. A human clarifies and
returns it to Ready. Preparation and merging remain human-controlled.

This is evidence for the approach, not code installed or managed by this fresh
repository.

### Permit expediting

A project manager asks:

> Every morning, check Trello for permits awaiting documents. Look in each
> project's Drive folder for missing files. Draft follow-up emails where
> something is still missing, but ask me before sending.

Setup establishes the relevant board and folders, document requirements,
recipients, and approval boundaries. A demonstration shows the proposed drafts
and their reasons. Trello, Drive, and email retain their existing roles.

The core should not need PR, permit, ticket, or document-checklist objects.
Domain knowledge belongs in skills and tool-specific scripts.

## Trust and control

- Editing and testing are separate from deployment and activation.
- Approval to change files does not authorize external actions.
- Preview must not launch agents that can mutate external systems.
- Credentials stay out of tracked files, logs, and generated artifacts.
- Jobs need bounded resources, concurrency control, and recoverable failures.
- Human questions and failures need visible handoffs, not silent retry loops.
- Deployed versions should be identifiable and independent of experimental edits.
- Pausing and rolling back should be understandable operator actions.

Instructions alone are not a security boundary. Access and consequential actions
need enforceable controls appropriate to the host and connected tools.

## What not to rebuild by default

- A blueprint DSL or universal capability catalog.
- Mandatory Temporal infrastructure.
- A visual programming language.
- A replacement for project tools or secrets management.
- A large provider abstraction before concrete integrations require one.

## First useful slice

Use the existing skills-and-scripts factory as a reference, not a mandate to
migrate live automation immediately.

1. Make factory status and requests for attention visible.
2. Help an agent edit skills and scripts with reviewable changes and focused tests.
3. Add explicit deployment, pause, resume, and schedule controls.

Choose the smallest implementation that makes a real factory easier to operate.
Validate the product against a second, non-engineering workflow before promoting
domain-specific conveniences into core abstractions.

Runtime, UI stack, hosting, integration contracts, and deployment architecture
are deliberately undecided.
