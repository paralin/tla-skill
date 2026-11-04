# Simplify the spec and the code together

A model is more than a proof. Once it passes, it is the cheapest place to find a
simpler program: you can delete a variable, merge two states or remove a
handoff in a few lines of TLA+ and learn in a second whether every promise
still holds. The code and the spec then move together, and each pass leaves
fewer things the code must keep coordinated.

## One pass

1. **Keep a faithful baseline.** Model the existing code and its callers, or
   the first proposed contract for new work. Check the required safety and
   liveness rules, and show its guards load bearing with mutants.
2. **Design a simpler candidate in the spec.** Look for:
   - flags that overlap, such as `running` and `stopping`, where some
     combinations are impossible or mean the same thing: replace them with one
     state variable whose values are the states that can actually occur;
   - a fact stored that can be derived from others: derive it;
   - a decision split across two lock sections or two messages, where the
     second step must recheck what the first saw: decide it in one;
   - an ownership transfer, intermediate state or retry path that exists only
     to repair a race another step created: remove the race instead;
   - a second copy of state another component already holds: read the owner.

   Add the candidate beside the baseline, as a `Design` constant with a config
   per value, so both run over the same bounds.
3. **Check the same promises.** The candidate keeps every observable promise,
   safety rule, liveness property and recovery path. Explain why each removed
   state was unnecessary. When the internal state graphs differ, check both
   against the same interface spec by refinement. A design that changes what
   callers or users observe is a product decision; raise it with the user
   rather than slipping it in.
4. **Establish that the code can enforce it.** For each action in the
   candidate, name the component and the real primitive that makes it atomic: a
   lock section, a compare-and-swap, a single write, a transaction. Merging two
   model actions is a claim about the code; it needs an actual atomic step, and
   a lock must not become a wait on slow work. Keep independent lifetimes,
   cancellation and crash outcomes that the program genuinely needs.
5. **Build the checked design.** Express its states in the responsible
   component, derive the dependent facts, and delete the displaced code paths,
   flags, rechecks and bookkeeping. Delete the baseline branch of the spec too,
   so the spec again models the code that exists, and keep each removed guard
   that still matters as a mutant.
6. **Verify the correspondence.** Walk every producer, consumer and failure
   path through the new code against the spec's actions. Run the real
   integration tests, measure latency, memory and I/O on the paths that
   changed, and record what the bounded model checks and what the tests and
   measurements establish.

Then run the next pass. Each pass is small enough to review on its own; a
redesign larger than the accepted scope goes to the user as a proposal with its
model and numbers.

## What to measure

`tools/tla -json` prints distinct states, generated states and depth for every
model. Compare complete runs with the same constants, rules and fairness:

| Design | Variables | Distinct states | Depth | Rules | Mutants |
| --- | ---: | ---: | ---: | --- | --- |
| baseline | | | | all pass | |
| candidate | | | | all pass | |

Fewer reachable states, with the same promises, is the target: it means fewer
combinations the code must keep consistent and fewer places for a race to
hide. Treat the count as evidence to explain, not a proof:

- A capped or unfinished run says nothing about the full graph.
- A model-only reduction, such as symmetry or a coarser abstraction, makes the
  checker cheaper without making the code simpler. Report it separately, with
  the mapping that keeps the rules intact.
- Removing a derivable field can leave the state count unchanged and still be
  worth doing: less bookkeeping in the code and a smaller state vector. Report
  that benefit on its own line.
- Adding a ghost variable to rule out impossible histories can raise the count
  by distinguishing histories the model used to merge. Measure what the
  representation permits, not only the number.
- Before removing a field the rules seem not to use, trace its every producer,
  reset and reader in every config and mutant; a field idle under one rule may
  be needed to check another.

## The worked example as a pass

Suppose the Worker in `example/worker` had started as two flags, `running` and `stopping`,
and a loop that read the queue in one lock section and checked `stopping` in
another. A baseline model of that code finds the defect in six steps: the loop sees an
empty queue; a Submit appends a job; Stop sets `stopping`; the loop reads
`stopping` and exits; the accepted job never runs. The simpler candidate, the code in the example, keeps
one `phase` variable whose only values are the three states that occur, and
decides "pop a job" or "finish draining" in one lock section. It removes the
intermediate "checked the queue, not yet the flag" state and the impossible
flag combinations, and it fixes the defect without a new check. The split lock
section stays on as a mutant, so the spec proves the single section is load
bearing.
