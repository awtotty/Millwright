# Millwright

Build and operate small agent factories using ordinary skills and scripts.

Millwright is a workbench for turning repetitive work into understandable,
bounded automation. An operator should be able to describe a job conversationally,
preview what it would do, and control when it runs. A technical user should be
able to inspect and edit the same underlying files.

**One system, different levels of exposure. Hide implementation details, not
behavior or authority.**

## Starting point

This repository is a clean-slate product foundation, not yet an implementation.
The previous protocol, SDK, CLI, and Temporal examples remain available in Git
history, before the reset commit.

The practical foundation is simple:

- **Skills** explain how agents should do a job.
- **Scripts** decide when work is eligible and launch bounded agent jobs.
- **Host controls** provide scheduling, locks, resource limits, and credentials.
- **Existing tools** remain authoritative for the work they already manage.

The first reference case is an existing engineering factory: two skills and three
scheduled scripts for implementation, review, and repair. The product must not be
limited to engineering: a permit-expediting manager using Trello, Google Drive,
and email should be able to use the same machinery.

## Direction

Start from a real factory, make its behavior visible, and make it easy to change
safely. Do not begin with a new workflow language or a general-purpose engine.

See [the product vision](docs/vision.md) for the intended experience and
[agent guidance](AGENTS.md) for development principles.
