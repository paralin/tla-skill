# Defects, traces and mutants

## Read each counterexample against the code

A trace is a claim about the code, and a spec can be wrong. Walk each step of
the trace in the source before fixing anything. When the code does not allow a
step, such as a value read under a lock the spec let another action change,
fix the spec and say so. When it does, the trace is the reproduction: write the
regression test from it, scheduling the steps in the same order.

## Work a defect through the spec

A defect in a lifecycle, protocol, lock or storage path is a rule the code
breaks, and a spec finds every path to it where a test finds one. Use the spec
when the defect needs an interleaving, a lock, a retry, a restart or a crash to
happen; a defect one call reproduces needs only a test.

1. **Find the spec** in the package and the packages it calls. With none, write
   one of the current code, scoped to the mechanism that broke.
2. **Reproduce in the checker.** State the broken rule as an invariant, or as a
   temporal property for a hang or starvation, start `Init` from the state
   production was in, and run it. Walk the trace in the source, then write the
   regression test from it.
3. **Find why a passing spec missed it.** When a spec existed and passed with
   the defect in place, the same gap will hide the next one. Name it and close
   it in the same change:
   - the spec trailed the code: the code takes a step, or skips a guard, that
     the spec does not;
   - the spec stopped at a boundary: a caller, a consumer in another package,
     or the lock of the component below;
   - the spec checked a setting production does not run;
   - the spec could not finish, so it checked nothing.
4. **Look for the simpler fix.** Before adding a check, ask which coordination
   let the defect happen and whether the model shows a design without it (see
   simplification.md). The best fix often deletes a state.
5. **Ship the fix with the spec.** The fix changes the spec in the same
   commit, and the check passes.
6. **Keep the defect as a mutant**, so a later change that brings it back
   fails the build.

When the running code breaks a rule and its fix must wait, keep the rule in
the spec, leave it out of the default config with a comment naming the change
that will restore it, and save its trace with the issue.

## Mutants

A spec that passes may check nothing. For each guard the code relies on, such
as a recheck after acquire, a signal after a write, a barrier before a release
or a decision made inside one lock section, list a mutant in
`<Name>.mutants.json` beside the spec:

```json
[
  {
    "name": "Stop does not signal",
    "replace": [
      ["  /\\ spc = \"signal\"\n  /\\ wake' = TRUE",
       "  /\\ spc = \"signal\"\n  /\\ UNCHANGED wake"]
    ],
    "expect": "deadlock"
  }
]
```

- `replace` is a list of `[from, to]` pairs applied to the spec's source in
  memory. Each `from` must occur exactly once, so a mutant fails loudly when
  the spec it targets changes. Several pairs can add an action and wire it into
  `Next`, as the example's split lock section does.
- `expect`, when set, is text the broken rule's name must contain, such as an
  invariant name, `deadlock`, or a module name for a refinement.
- `config`, when set, names the config to check; the default is `<Name>.cfg`.

The runner checks every mutant after its spec's models. A mutant passes the
run, printed `kill`, when the checker finds a counterexample to the expected
rule. It fails the run when the spec still passes (`LIVE`), when it breaks a
different rule (`MISS`), or when its text no longer matches (`stale`). A parse
or evaluation error never counts as a kill. Set `TLA_MUTANT_TRACES=1` to print
each killing trace; include the traces you relied on in the commit or design
document.

A mutant that stays live means one of two things, and both are findings:
the spec does not model what the guard protects, so extend the spec; or the
guard protects nothing, so delete it from the code. In the example, dropping
Submit's signal broke nothing until the spec gained `AcceptedRuns`, a promise
that a job runs even if Stop is never called; that is the promise the signal
keeps.
