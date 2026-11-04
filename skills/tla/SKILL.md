---
name: tla
description: Use when writing or changing code that holds state across steps (a lifecycle, a lock, a queue, a protocol, a cache, storage, a retry, a screen's states), when a defect needs an interleaving, a restart or a crash to happen, or when simplifying such code. Models the whole program in TLA+, with each spec in a .tla file beside the code it describes, checks the specs with tla-ts, and uses the model and the code together to make both simpler.
---

# TLA+ beside the code

A test walks one schedule. A model checker walks every interleaving the code
allows, every crash point and every restart, and returns the shortest path to
each broken rule. This skill keeps a TLA+ model of the whole program in the
repository, one spec beside each component's code, and treats the spec and the
code as one design that you make simpler together.

Three rules carry the rest:

1. **Model the entire program.** Every component that holds state has a spec,
   or a written reason it needs none, and the specs compose through abstract
   interfaces into a model of the whole program. See
   [whole-program.md](references/whole-program.md).
2. **Each spec sits next to its code.** `worker.go` and `Worker.tla` share a
   directory, change in the same commit, and are checked in the same build.
3. **Optimize the spec and the code together.** Model the code as it is, find a
   simpler design in the model, build it, delete what it displaces, and
   repeat. See [simplification.md](references/simplification.md).

## Setup

Use **tla-ts**, a TLA+ model checker written in TypeScript, not TLC or the Java
tools. It needs only Node 20 or later (or Bun), checks the same TLA+ and config
files as TLC, and runs about twice as fast.

This skill's `tools/` directory is a self-contained setup:

| File | Purpose |
| --- | --- |
| `tools/tla` | Entry point. Installs the pinned tla-ts on the first run, then runs `check.mjs`. |
| `tools/check.mjs` | Finds and checks every model and mutant under the paths given. |
| `tools/package.json`, `package-lock.json` | Pin tla-ts at 0.0.8. |
| `tools/update-tla-ts.sh` | Moves the pin to the latest tla-ts release. |
| `tools/modules/` | Shared modules any spec can `EXTENDS` or `INSTANCE`, such as `Surface.tla` for screens. |

Run it on a directory, a `.tla` or a `.cfg`; with no path it checks the working
directory:

```sh
<skill-dir>/tools/tla .                 # every model and mutant under .
<skill-dir>/tools/tla pkg/worker        # one package
<skill-dir>/tools/tla -json pkg/worker  # one JSON object per result, for records
<skill-dir>/tools/tla -workers 4 .      # parallel search on a large model
```

Each line gives the verdict, distinct states, search depth and time. A failure
prints the broken rule and its shortest trace, one state per line, with only
the variables that changed. The run exits 1 when a model fails or a mutant
survives and 2 when it finds no model, so it works as a build step. Try it on the worked example first:
`<skill-dir>/tools/tla <skill-dir>/example`.

To add it to a repository, copy `tools/` to a path such as `tools/tla/`, add
`node_modules/` to its ignore file, and add a check script that runs it on the
source tree, such as `"check:tla": "tools/tla/tla src"` in `package.json` or a
`check-tla` Makefile target. Run that check in CI and in the same local loop as
the build, so a spec that drifts from its code fails the build that drifts it.
When the user's project already pins a checker, use theirs.

## Where specs live

Each spec sits in the package it models:

```
pkg/worker/
  worker.go
  Worker.tla            the spec of worker.go
  Worker.cfg            the default model: production's settings, small constants
  Worker-restart.cfg    another model of the same spec, Worker-<variant>.cfg
  Worker.mutants.json   guards that must be load bearing
  WorkerApi.tla         the abstract interface callers' specs build on (no .cfg)
```

- A `.tla` with no `.cfg` is a helper module, checked through the specs that
  use it.
- The module comment names the functions each action models, the callers
  found from source and whether each is modeled, and what the spec leaves out
  and which spec covers it. The reader must know what passing does and does
  not show.
- Name each action after the function or step it models, so a trace reads as
  a walk through the code.
- One copy of each spec exists. A spec of new work can start in the design
  document's directory before the code exists; the change that writes the code
  moves the spec beside it, and the document links the new path.
- When code changes a modeled behavior, its spec changes in the same commit.
  A code review that sees a modeled path change without its spec treats that as
  a missing check.

## The loop

Run this loop for any change to code that holds state, and for any defect that
needs an interleaving, lock, retry, restart or crash to happen.

1. **Find the spec.** `rg --files -g '*.tla' <dir>` in the package and the
   packages it calls. The coverage list (see whole-program.md) says which
   component has one.
2. **Model the code that exists** before any fix or redesign, following
   [modeling-code.md](references/modeling-code.md). A spec of the intended
   design passes while the code fails. For new code, model the proposed
   contract first.
3. **Check it, and read every trace against the source.** A trace is a claim
   about the code. When the code cannot take a step the trace takes, the spec
   is wrong: fix the spec. When it can, the trace is the reproduction: write the
   regression test from it. See
   [defects-and-mutants.md](references/defects-and-mutants.md).
4. **Show each guard is load bearing.** For each check, recheck, barrier, lock
   or signal the code relies on, add a mutant that removes it to
   `<Name>.mutants.json`. Each must break a named rule. A mutant that survives
   means the spec misses what the guard protects, or the guard is dead code.
5. **Simplify jointly.** With the baseline passing, design a simpler candidate
   in the spec, check it against the same promises, establish that real
   primitives can enforce each of its steps, build it, and delete the code and
   spec branches it displaces. Repeat in later passes. See
   [simplification.md](references/simplification.md).
6. **Land the spec with the code.** The default config runs production's
   settings, the check passes, and the commit message states what the bounded
   model checks and what it leaves out.

## Bounds

Model checking is exhaustive only inside finite bounds. Use the smallest
constants that reach every interleaving the rules care about: two or three
actors, two or three items, sequence numbers that wrap. Each default config
should finish in about a second, so it can run on every build. Put a larger
model in a second config that a slower job runs. A spec whose state space has
no bound, such as a counter that only grows, never finishes: bound it with a
constraint or a modular value. A capped or unfinished run checks nothing past
its prefix, so never report one as passing.

## Before you finish

- Every component the change touched that holds state has a spec beside it,
  or a line in the coverage list saying why it needs none.
- The spec's module comment lists the modeled functions and callers, and
  what is left out.
- The default config runs production's settings and passes.
- Every guard the change relies on has a mutant, and every mutant dies.
- Every trace you acted on was walked in the source.
- A simplification pass ran, and its result is recorded: the states removed,
  the code deleted, the obligations kept, and the measured counts.
- The commit carries spec and code together.

## Worked example

[example/worker](example/worker) is a Go job queue with its model beside it:

- `worker.go` holds one lifecycle `phase` that moves running, draining,
  stopped, and decides "pop a job" or "finish draining" in one lock section.
- `Worker.tla` models each lock section, channel operation and job run as its
  own action, checks safety, liveness and a refinement of `WorkerApi.tla`, and
  stops at a narrow `Done` state, so the deadlock check stays meaningful.
- `Worker.mutants.json` removes four guards. Each dies: splitting the
  take-or-stop lock section strands an accepted job in six steps; accepting
  after Stop breaks the interface; dropping either signal starves the loop or
  hangs Stop.
