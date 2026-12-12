# Component roles

`core/component` declares the roles core's parts play for each other: [inbound](glossary.md#inbound), [outbound](glossary.md#outbound), [router](glossary.md#router) and [handler](glossary.md#handler). Modules never see them; their contract is `spec`.

| Role | Interface | Implemented by | Called by |
| --- | --- | --- | --- |
| Inbound | `component.Inbound` | `core/inbound` | built by the builder; activated by `run` |
| Outbound | `component.Outbound` | `core/outbound`, `core/outbound/group` | the handler, via the router's `Decision` |
| Router | `component.Router` | `core/route/router` | the handler, per TCP connection or UDP destination |
| Router traffic informant | `component.RouterTrafficInformant` | `core/route/informant` | the router, when a rule asks |
| Traffic handler | `component.TrafficHandler` | `core/route/handler` | every inbound |

Calls go one way: an inbound accepts and calls its handler; the handler asks the router, gets a `Decision`, dials the outbound it names and relays. Nothing calls back up.

**Inbound.** `Tag`, `Activate(ctx, handler)` (returns once ready; bound to one handler for life) and `Close`. `UserManagingInbound` adds `UserManager()`, found by assertion.

**Outbound.** `Tag`, `Networks`, `DialStream`, `CreateDatagram`, `Close`. Dials take the whole `spec.Metadata`, so an outbound sees the user and source (a proxy outbound derives the XUDP Global ID from the source). `Networks` is what it can carry; a group reports its members' intersection. Optional capabilities, found by assertion:

| Interface | Adds | Implemented by |
| --- | --- | --- |
| `ProbingOutbound` | `StartProbing(ctx)`, called once when traffic is about to flow, never while building | `urltest`, `fallback` |
| `GroupStateReporter` | `MemberTags`, `CurrentMemberTag` | groups |
| `SelectableOutbound` | `SelectMember(tag)`, returning the previous member | `selector` |
| `CarryingOutboundsReporter` | tags of the outbounds beneath a stream | a group's stream |

`TagsOfOutboundsThatCarried` turns the last into the list statistics count under.

**Router and Decision.** `Route(ctx, informant)` returns a `Decision`: an `Outbound` and the `Rule` location. A nil `Outbound` is a block (`IsBlock`), a decision and not an error.

**Informant.** `Metadata()`, `Sniff(ctx, sniffers, timeout)`, `Resolve(ctx, serverTag)`. It works only when asked and remembers the answer; neither rewrites the destination. The handler makes one per TCP connection or UDP destination and keeps the stream, so the router never touches traffic.

**Handler.** `HandleStream` and `HandleDatagram`; both return when the conversation ends.

**Errors.** `ErrOpeningDatagramForDestination` (a multi-destination datagram could not open a way to a new destination; counted as the outbound failing to open) and `ErrNoSuchMember` / `ErrNotSelectable` (for `SelectMember`).

## Source

- [core/component](https://github.com/we-apranik/apranik/tree/main/core/component): interfaces and sentinels, no logic

## Rules and checklist

- Modules never import `core/component`. A role a module needs belongs in `spec`: the owner decides.
- The router never holds the stream; anything it needs goes through the informant.
- A block is a `Decision` with a nil outbound, never an error.
- Optional capabilities are separate small interfaces, asserted where used.
- A new role method must be implemented by every implementation, test doubles included.
