# Modeling code that exists

Write the spec of the current code first, before any fix, and name each action
after the function or step it models. A spec of the intended design passes
while the code fails.

## Faithfulness

- **Model every caller, found from source.** Search for whatever creates or
  calls the component, such as `rg 'worker\.New\(|\.Submit\('`, rather than
  trusting the request or a plan. Name each caller in the module comment as
  modeled or left out, with the reason. Model how each caller ends (success,
  error, cancel, timeout, crash) and what it keeps afterwards, such as a
  cursor, a handle or a cached value, and state invariants over what it keeps,
  not only over the component's own state.
- **One action per step that can interleave.** Each goroutine or thread step,
  lock section, channel send or receive, write and read that another actor can
  run between is its own action. Keep a request apart from its effect: "Stop
  requested" and "the loop saw Stop" are two states, and the defect usually
  lives between them. Merging two steps into one action claims the code makes
  them atomic; check that it does.
- **Platform primitives at their real semantics.** Model each primitive as
  weakly as the platform defines it: a buffered channel of one drops a second
  send under `select default`; on macOS `fsync` does not flush the drive cache
  and `F_BARRIERFSYNC` orders writes without making them durable; a POSIX file
  lock belongs to the process, so a second lock in the same process succeeds;
  a rename is atomic only within one file system. A spec that gives a
  primitive stronger semantics than the platform passes with the bug in place.
- **Crash outcomes as invariants.** Keep what the disk holds as its own
  variables, separate from what the process believes, with one view for each
  ordering the platform allows. State recovery as an invariant over every
  view: whatever a crash leaves must recover every write the code reported
  durable.
- **Start where production starts.** Let `Init` reach every state the code
  starts from, such as a queue already full after a restart or a lock file left
  by a crashed process, not only the empty one.
- **The settings production runs.** A constant that mirrors a flag or config
  value gets a config at the deployed value, and that config is the default
  one. A spec checked only under a setting production leaves off passes while
  production fails.

## Rules

- **Safety as invariants.** Each rule a reader would agree to, in their words,
  such as "Stop returns only after every accepted job has run", becomes an
  `INVARIANT`.
- **Hangs as liveness.** An invariant catches a wrong state; a hang, such as a
  waiter nobody wakes, needs a temporal property (`P ~> Q`) with weak fairness
  (`WF_vars(A)`) on the actions that must keep running, such as a goroutine's
  loop. Put no fairness on actions a caller may never take, such as calling
  Stop, so the checker also explores the runs where it never happens.
- **Interfaces as refinement.** Check the component against its interface
  spec with `Refines == API!Spec` as a property (see whole-program.md).
- **End deliberately.** A state with no next action is a deadlock. Add a named
  terminal action, `Done == <every call returned> /\ UNCHANGED vars`, rather
  than a blanket `\/ UNCHANGED vars` in `Next`; the deadlock check then still
  finds the states where something is stuck, as the example's "Stop does not
  signal" mutant shows.

## Idioms

- `EXTENDS` what the spec uses: `+`, `<` and `..` come from `Naturals`,
  `Cardinality` from `FiniteSets`, `Append` and `Head` from `Sequences`. The
  runner names the module when one is missing.
- Model values for identities: `CONSTANTS Jobs, None` with `Jobs = {j1, j2}`
  and `None = None` in the config.
- Comparing designs: a `CONSTANT Design` with one config per value, such as
  `Worker.cfg` and `Worker-flags.cfg`, so each design gets its own verdict and
  state count over the same rules.
- Interchangeable actors: `SYMMETRY` over a permutation set cuts the state
  space without changing what is checked.
- A refuted design that should stay on record: keep it as a `Design` value no
  config selects, and quote its counterexample in the commit or design
  document, because a failing config fails every build.

## Scope

Model one mechanism per spec, with the smallest constants that reach every
interleaving. Say in the module comment what the spec leaves out and which
spec covers it, so the next reader knows what passing does and does not show.
