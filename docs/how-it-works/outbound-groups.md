# Outbound groups

A [group](glossary.md#group) is an outbound that connects nowhere itself: per connection it picks one of its members (other outbounds, by tag). `core/outbound/group` builds `urltest` (fastest), `fallback` (first that works) and `selector` (the one a person chose). Core builds groups, not modules; the three are reserved protocol names; no `spec` change was needed.

## What every group shares

The `memberSet` holds the tag and members, which the builder owns: **closing a group never closes its members.** `Builder.BuildOutbounds` builds groups after their members, so a group may name a group.

- **Networks** are the intersection of the members'. A proxy plus freedom does not claim UDP, so UDP never leaves directly just because the proxy was down.
- **Walking.** `dialStreamInOrder` and `createDatagramInOrder` try members in the group's order and use the first that connects. If all fail, the error joins them ("every member failed"). A cancelled context stops the walk.
- **Reporting.** Streams and datagrams come back wrapped with the tags of the member and anything beneath it (`CarryingOutboundTags`), so a connection counts under the group and the member.
- **A UDP session picks its member once** and keeps the datagram, so a probe never moves it mid-flight.

## Probing

`urltest` and `fallback` share a `prober`; a selector has none.

- **One probe** is one [`DelayTester.MeasureDelay`](outbounds.md#the-delay-tester) through the member. Defaults are the group's own (PROVISIONAL): `https://www.gstatic.com/generate_204`, every 5 minutes, 10 second timeout, `200-299` passes.
- **A round** probes all members in parallel, waits, and passes the results to the strategy (unless shutting down). Results are logged at debug; "Group switched member" at info when the first choice changed.
- **The health view** is one immutable `memberHealth` (who passed, latency, try order) swapped through an `atomic.Pointer`, so connections read it without a lock.
- **Before the first round** all members count as passed, in config order. `StartProbing` is called by `run` when traffic is about to flow and never by `check`, so checking dials nothing. `Close` stops probing and waits.

| Group | Strategy | Order tried |
| --- | --- | --- |
| `fallback` | `firstThatPassed` | Passed members in list order, then failed |
| `urltest` | `fastestWithinTolerance` | Current member if it passed, then the rest by latency, failed last |

A failed member is tried last, not never. If every probe fails, `urltest` keeps its last good member and `fallback` uses list order. `urltest` switches only when its member failed or another is faster by more than `tolerance` (50 ms, PROVISIONAL), so it does not flap.

## Selector

No probe; it moves only when asked. It starts on its first member; `SelectMember(tag)` swaps atomically and returns the previous tag, or `ErrNoSuchMember`. A failing chosen member fails the connection: the choice is the person's. For automatic behaviour, choose a `fallback` or `urltest` as the member. Nothing is saved; a reload starts on the first member. Closing the previous member's conversations happens in the [API provider](apis.md), not here.

## Source

- [core/outbound/group](https://github.com/we-apranik/apranik/tree/main/core/outbound/group): `members.go`, `prober.go`, `urltest.go`, `fallback.go`, `selector.go`, `defaults.go`

## Rules and checklist

- A group never closes members or dials its own transport; it dials through members' `DialStream`.
- A probe is never routed and never runs while building or checking.
- Read group state without a lock: replace the health view whole.
- Defaults live with the groups, not in the delay tester.
- A selector never moves by itself.
- A new group type is its own struct on the `memberSet` plus a reserved name in the registry; a prober strategy implements `probeStrategy.next`.
- `load-balance`, saving a selector's choice and a `dns` probe are parked: a design decision.
- Tests: `group_test.go`, `selector_test.go`, and a connection-path benchmark.
