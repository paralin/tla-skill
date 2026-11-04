# Model the whole program

A spec of one function shows that function is safe given the steps around it.
Most real defects live in those surrounding steps: the caller that releases
before the write is durable, the second caller in the same process, the retry
after a timeout, the consumer in another package that assumed an ordering
nobody promised. So the goal is a model of the entire program, not of the one
mechanism that broke this week.

A single spec of the whole program would not finish: the components' state
spaces multiply. The whole-program model is instead a tree of specs, built the
way the program itself should be built, from small primitives composed into
layers.

## The tree of specs

- **Each component has an implementation spec** beside its code, modeling its
  real steps: each lock section, write, read, send and receive another actor
  can run between.
- **Each component also exports an interface spec**, such as `WorkerApi.tla`:
  the states and steps its callers can observe, with none of its internal
  steps. It has no config of its own.
- **The implementation refines its interface.** The implementation spec maps
  its variables onto the interface's and checks the interface as a property:

  ```tla
  API == INSTANCE WorkerApi WITH
    open <- phase = "running",
    pending <- Accepted \ ran,
    stopped <- done
  Refines == API!Spec
  ```

  Each implementation step must then be an interface step or leave the
  interface unchanged. The checker finds any internal step that leaks a state
  callers were promised they would never see.
- **A component's spec builds on the interfaces of the components it uses**,
  never on their implementation specs. A store's spec instances the disk
  interface; a sync spec instances the store interface and the network
  interface.
- **The program spec sits at the root**, beside the program's entry point. It
  composes the top components' interfaces and checks the end-to-end promises
  a person relies on: an acknowledged write survives a crash, every button on
  screen works, a stopped service lets go of its resources, two devices
  converge.

Because each layer refines the one it presents, the end-to-end promises
checked at the root hold for the real components, inside each model's bounds,
and no single model holds more than one layer's state.

## Coverage

Keep a coverage list at the repository root, such as `SPECS.md`, with one row
per component that holds state:

| Component | Machine | Wrong state costs | Spec | Status |
| --- | --- | --- | --- | --- |
| `pkg/worker` | lifecycle, queue | lost job, hung Stop | `Worker.tla`, `WorkerApi.tla` | modeled, 4 mutants |
| `pkg/store` | writer, flush, recovery | lost acknowledged write | `Store.tla` | todo |
| `pkg/config` | none: read once at start | | | needs none |

The program is fully modeled when every row has a passing spec, with mutants
for its guards, or a reason it needs none. A component needs none when it
holds no state across calls, or when its state belongs to a component below it
that has a spec.

Build the list from source, not from memory: search for goroutines, locks,
channels, timers, retries, state enums, status fields, files and network
connections, and give each package that has them a row.

## Order

Cover components in order of what a wrong state costs:

1. Code that deletes or rewrites stored data: garbage collection, compaction,
   migrations, cleanup. A wrong state there loses data beyond repair.
2. Code that acknowledges durability: writers, flushers, commit paths,
   recovery after a crash.
3. Code that grants or revokes access: sessions, locks, leases, keys.
4. Lifecycles that can hang: start, stop, restart, reconnect, shutdown.
5. Screens: each control's states and who may act in each.

Within a rank, start where defects cluster. Each new spec models the code that
exists and its callers; its counterexamples are the first findings.

## Screens are part of the program

A screen is a state machine too. Its spec models who reaches it (a first-time
visitor, a returning one, one without permission, one offline), the data it
shows (empty, one, many, stale, failed), and for each person in each state the
actions shown and whether the component that enforces each action allows it.
`tools/modules/Surface.tla` holds two rules every screen keeps:

```tla
S == INSTANCE Surface WITH People <- People, Actions <- Buttons,
       Shown <- Shown, Allowed <- Allowed, Next <- Hint
EveryShownActionWorks == S!EveryShownActionWorks  \* no button that fails
NobodyIsStuck == S!NobodyIsStuck                  \* something to do, or a hint
```

A platform limit belongs in the spec. If a chat message shows the same
buttons to everyone who sees it, give buttons to messages and derive what each
person is shown from the messages they see; a spec that gives each viewer
private buttons passes while the screen fails. The screen spec builds on the
interfaces of the components behind it, like any other spec.

## What a pass shows

A passing tree shows that, inside each model's bounds and settings, every
modeled step of every modeled component keeps the rules, and that each layer
behaves as the interface above it assumes. It does not show anything about a
step the spec merged, a caller it left out, a setting production runs that no
config checks, or a component with no row. The module comments and the
coverage list say which is which, so state the limits beside the claim.
