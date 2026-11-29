---
name: mit-fr
description: Use when analyzing, designing, or refactoring a system or module boundary with MIT Axiomatic Design (FR/DP independence matrices) and Parnas's hidden-decision criterion. Produces a kinded S/I/R design matrix, layer verdicts, a module-secret change walk, and concrete splits or stagings.
---

# MIT FR/DP Design Matrix Analysis

Analyze a component, system, or proposed architecture by pairing MIT Axiomatic Design's Independence Axiom (Functional Requirements vs. Design Parameters) with D. L. Parnas's information-hiding criterion.

A matrix is **uncoupled** when it is diagonal (each DP adjusts one FR), **decoupled** when it is lower triangular in some order of matched FR/DP pairs (each DP adjusts its FR with earlier DPs fixed), and **coupled** otherwise.

## 1. Define scope and extract FRs

1. Name the target component, revision or branch, and the configuration being analyzed (for example, production defaults).
2. Extract Functional Requirements (FRs) from the component's contract, callers, product requirements, and past incidents (including requirements not yet met).
3. State each FR as an **outcome alone**:
   - Do not name a mechanism inside the FR.
   - Do not embed a non-interference clause inside the FR (for example, "keep unrelated writers from waiting"), because that puts the matrix's own test inside the requirement. Give the outcome its own bound instead (for example, "a write holds the writer only for its own edits").
   - Split any FR that bundles two independent outcomes.
4. Match each FR to one Design Parameter (DP): the mechanism or policy chosen to produce that outcome (cite `file:line` when analyzing existing code).
5. **Decompose above ~8 FRs:** when a component needs more than about eight FRs, decompose it into child components and analyze each separately, just as Axiomatic Design decomposes a DP into the next level's FRs.

## 2. Build and type the design matrix (`S`, `I`, `R`)

Build a square matrix with one row per FR and one column per matched DP. A cell at row `i`, column `j` is nonzero when `DPj` directly influences `FRi`'s correctness, latency, availability, or completion.

Give every off-diagonal cell its **kind** (and cite the code path `file:line` when reading source):

- **`S` (service):** `FRi` needs `DPj`'s result (for example, replication needing accepted authority, or a reference needing its bytes stored first). Mark `S` only when the outcome itself requires the edge.
- **`I` (shared implementation):** one decision in `DPj`'s code also decides `FRi` (for example, one generation counter or retry loop owning unrelated outcomes). Splitting the decision removes the edge.
- **`R` (contention):** `FRi` waits on a resource `DPj` holds (such as a lock, a writer, a worker pool, or a durability fence). A shorter hold lessens the wait; only a separate resource removes it.

Rules for filling cells:
- A cell carries two kinds (for example, `I, R`) when its path shows both.
- A cell without a concrete mechanism or code path is `0` (no direct influence at this decomposition).
- Mark a cell `S` only when the outcome requires it; an edge that is merely hard to remove is `I` or `R`.

Counting all three kinds together calls nearly every component with a shared lock or credential coupled, which hides what to change. Typing by `S`, `I`, and `R` separates required dataflow from avoidable coupling.

## 3. Compute layer verdicts

Evaluate each layer separately:

- **`I` and `R` layers:** count the off-diagonal `I` and `R` cells. The target is **zero**.
- **`S` layer:** find an ordering of matched FR/DP pairs that makes the `S` cells lower triangular, or list the two-way `S` pairs (cycles) that prevent one.
- **Whole matrix:** report the minimum number of off-diagonal cells left above the diagonal over all orderings of matched FR/DP pairs, along with one ordering that achieves it. (For 8 or fewer pairs, enumerate all permutations; above 8, report the best ordering found and say so.)

Compare a component's counts only against a reanalysis of the **same** FRs, never against another component, because counts depend on how finely FRs are split.

## 4. Run Parnas's hidden-decision walk

For each module or boundary in scope:

1. **Name the secret:** state the difficult or likely-to-change decision the module hides (data representation, storage layout, ordering rule, retry policy, or wire/internal protocol).
2. **Walk one likely change:** trace what happens if that decision changes. Which other modules or callers must be edited?

A clean method interface still fails this test if callers must know an incidental enumeration order, timing assumption, or shared protocol.

## 5. Propose the smallest split or staging

- **For each `I` or `R` cell:** specify the smallest DP split or resource separation that removes it (for example, separating a disposable cache from an authoritative store, or splitting a shared lock/decision) and state what the change costs. A DP that serves two FRs is usually two DPs bundled together; state how to separate them.
- **For each two-way `S` pair:** specify the staging that makes the dependency one-way (such as acquiring authority before exchanging content), or record why both directions are genuinely required.

## Output template

```markdown
# Design Matrix: <Component Name>

- **Target / Revision:** `<component / path / rev>`
- **Configuration:** `<production config / mode>`

## 1. FR / DP Mapping

| ID | Functional Requirement (outcome) | Design Parameter (mechanism) | Source (`file:line`) |
|---|---|---|---|
| FR1 | ... | DP1: ... | `...` |

## 2. Typed Design Matrix (`S` / `I` / `R`)

| FR \ DP | DP1 | DP2 | DP3 |
|---|---|---|---|
| FR1 | DP1 | 0 | `I` |
| FR2 | `S` | DP2 | 0 |
| FR3 | 0 | `R` | DP3 |

### Off-diagonal cell evidence
- **FR1 / DP3 (`I`):** `<mechanism or file:line>`
- **FR2 / DP1 (`S`):** `<mechanism or file:line>`
- **FR3 / DP2 (`R`):** `<mechanism or file:line>`

## 3. Layer Verdicts
- **Avoidable couplings (`I` / `R`):** `<count>` (`I`: `<n>`, `R`: `<n>`)
- **Service edges (`S`):** `<lower triangular order, or two-way pairs>`
- **Minimum above diagonal:** `<min>` of `<total>` in order `<FRa, FRb, ...>`

## 4. Parnas Hidden-Decision Walk
- **Module `<Name>` secret:** `<concealed decision>`
- **Likely change walked:** `<change>` -> **Callers affected:** `<none / list>`

## 5. Recommended Splits and Staging
1. **Remove `<FRi/DPj>` (`I`/`R`):** `<smallest split or resource separation>` (Cost: `<...>`)
2. **Stage `<(FRa, FRb)>` (two-way `S`):** `<staging or justification>`
```
