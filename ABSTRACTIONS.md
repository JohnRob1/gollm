# Finding abstractions for gollm

Look for **many lines of predictable Go that depend on a few questions of intent**.
The programmer states the goal and policy. The compiler enumerates legal plans.
A local model picks among named alternatives or abstains. A reader should be
able to explain the generated code by reading the goal and those choices.

## How to discover one

1. **Compare solutions across domains.** Put hand-written implementations side
   by side, erase domain names, and mark what stays the same. Keep the shared
   control flow. Turn the differences into questions a reviewer could answer
   from the original names, types, comments and uses.
2. **Define the typed boundary.** Specify input and result types, available
   operations and required policies. A string has unbounded practical variety,
   but a given record has finitely many declared string fields. Choose among
   those fields. Leave arbitrary formulas and business rules to the caller.
3. **Enumerate plans before asking the model.** Write down the allowed operations
   and bound their composition. Check that the hand-written solution is
   expressible. If it is missing, revise the abstraction or reject the case.
   A model forced to pick the closest legal answer can silently change behavior.
4. **Shrink each decision.** Eliminate impossible plans first. Resolve forced
   steps mechanically. For the rest, show only choices that can still lead to
   a complete plan. Measure how many alternatives the local model can reliably
   distinguish on calibration examples. Split larger questions or abstain.
5. **Check the whole result.** Reject unsupported choices, conflicting decisions
   and unresolved obligations. Emit plain Go at compile time and type-check it.
   Correct types alone cannot establish intent.

## Candidate abstractions

| Recurring problem | Typed inputs and explicit policy | What the model picks | What the compiler supplies |
|---|---|---|---|
| Reconcile two collections | `[]A`, `[]B`, unique keys, duplicate policy | A pair of compatible identity fields | Indexing, duplicate checks, matched and unmatched records |
| Summarize records | `[]T`, result schema, allowed reductions | Grouping field and measure for each result | Grouping loop, accumulators and finalization |
| Assemble a value | Available values, typed constructors, target `T`, allowed effects | Which viable provider fills a role | Dependency ordering, shared results and error propagation |
| Route events | Finite event variants, typed handlers, required coverage | Which compatible handler owns each variant | Exhaustive dispatch and argument passing |

## Worked example — reconcile two collections

A warehouse compares a shipment with a receipt. Both records contain two
strings and one integer.

| Shipment | Receipt |
|---|---|
| `TrackingCode string` | `ParcelRef string` |
| `OrderRef string` | `PurchaseRef string` |
| `Weight int` | `Units int` |

There are nine field pairs. Equal types leave five. The schemas declare only
the string fields eligible as identifiers, leaving four. The caller wants
**one match per parcel** and requires duplicate keys to raise an error.

If four choices are too many, ask which shipment identifier denotes a parcel,
then which receipt identifier corresponds to the chosen field. Each question
has two options. A carrier comment defining `ParcelRef` as the tracking code
supports `TrackingCode ↔ ParcelRef`. If the evidence cannot distinguish parcel
from order, stop. With a supported pair, the compiler generates the index, both duplicate
checks and the unmatched-record passes. The same plan compares two inventories.

## Choosing a narrowing strategy

- **Reduction** turns one-to-one assignments into bipartite matching. Discard
  an edge if fixing it makes a complete matching impossible.
- **Divide and conquer** solves disconnected components independently. Keep
  choices that compete for the same resource together.
- **Recursion** expands a constructor into smaller input obligations. Reject
  cycles and cap depth so the plan space stays finite.
- **Greedy selection** commits a forced choice immediately. A high model score
  alone gives no guarantee that a local choice preserves the intended plan.

## When to keep it

Apply the [README tenets](README.md#the-core-tenets-of-gollm) to each proposal.
Compare maintained lines against idiomatic Go across unrelated projects,
including declarations, annotations and overrides. Drop proposals that merely
move the work or never require a genuine model decision.

On unseen projects, record whether the intended plan survived pruning, the
largest menu, calls per task, and correct, wrong and abstained outcomes.
Measure the **99.8% local-model accuracy target on complete emitted solutions**
and report coverage (emitted / attempted) alongside it. Two independent 99.8%
decisions yield only about 99.6% joint accuracy. Keep a split only if it helps
the whole task, and reject designs that achieve accuracy by rarely emitting.
