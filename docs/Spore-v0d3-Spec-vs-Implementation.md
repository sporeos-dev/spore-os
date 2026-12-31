# Spore OS v0d3 | The written protocol and the running code

**Offline review | 29 December 2026 | Linux checkout**
Companion: [Guard walkthrough](./Spore-Guard-Flight-1.md). This review describes the checkout **before** applying any walkthrough examples. The experimental guard does not exist in the router being reviewed.

Related: [Security design notes for the hub, client libraries and core nodes](./Spore-Security-Design-Review.md) and [open-source adoption SWOT](./Spore-Open-Source-Adoption-SWOT.md).

**Evidence edition · reorganized 30 December 2026.** This file compares the written v0d3 contract with the checkout identified below. It distinguishes discrepancies, unanswered questions and proposed conformance cases. **For judgments, proposed fixes and the future of Spore**, see [Protocol design and potential](./Spore-Protocol-Design-and-Potential.md). Its sections 1–13 match these chapters; the proposed editing order, experiments and business comparisons moved there with their original numbers (14–19). The [three-layer scope check](#14-scope-of-the-three-layers) here is separate from the discrepancy count.

## How to use the evidence

- **10 minutes:** read the discrepancy index and the example in section 1.
- **After working on Guard:** read sections 3, 6, 9 and 12. They explain the promises a delivery veto inherits.
- **If thinking about node development:** sections 2, 4, 5, 7 and 8 contain the most immediately useful surprises.

- **If you just want to reason on paper:** section 13 converts the disagreements into observable transcripts and decisions.

| Jump | Spec sources |
|---|---|
| [[#1. Which implementation counts]] | `OVERVIEW.md`, architecture and scope |
| [[#2. Requests and final replies]] | `REQUEST.md`; `GRAMMAR.md` request, response, capability and handle |
| [[#3. Arguments streams and pipes]] | `GRAMMAR.md` arguments, flags, streams and piping |
| [[#4. Broadcast and subscriptions]] | `BROADCAST.md`, `GRAMMAR.md`, `ERRORS.md` |
| [[#5. Watch]] | `WATCH.md`, schema and client readiness |
| [[#6. Guard and Mutate]] | `GUARD.md`, `MUTATE.md` |
| [[#7. The seven roles]] | `ROLES.md` |
| [[#8. Manifest and schema]] | `MANIFEST.md`, `spore.manifest.v0.schema.yaml` |
| [[#9. Installation handshake and spawning]] | `HANDSHAKE.md`, installation and verification |
| [[#10. Reserved names and real grammar boundaries]] | `RESERVED.md` |
| [[#11. Errors and their audience]] | `ERRORS.md` |
| [[#12. Trust risk and permissions]] | `SECURITY.md` |
| [[#13. Conformance notebook]] | Cross-section scenarios, local tests, evidence boundaries |
| [[#14. Scope of the three layers]] | Local contracts and boundaries outside v0d3 |

## Discrepancy index

These are review IDs, not issue numbers. Some entries are incomplete specifications rather than disagreements. The linked sections contain the evidence.

| ID | Written promise vs observed behavior | Evidence |
|---|---|---|
| D01 | Piping says protected operations check the actor. The active gate uses the original requester; tests explicitly reject a delegated hub acting for a non-hub caller. | [3](#3-arguments-streams-and-pipes) · [12](#12-trust-risk-and-permissions) |
| D02 | `HandleInUse` is promised generally. Direct and synchronized requests return `Collision.Mycelium`; pipes and hints use `HandleInUse`. | [2](#2-requests-and-final-replies) |
| D03 | Broadcast has no reply, but the error reference promises the publisher `RouteNotAllowed`. That name isn't in either code table. | [4](#4-broadcast-and-subscriptions) |
| D04 | One final response is described as unconditional. A normal direct request has no general response timer in the inspected router; synchronized and pipe waits have different limits. | [2](#2-requests-and-final-replies) |
| D05 | A manifest can declare watches, the shared parser and clients implement their frames, but the Go hub has no watch declaration field or operational watch lifecycle. | [5](#5-watch) |
| D06 | Schema says `app` may be a command such as an interpreter plus arguments. The hub constructs one executable path. | [8](#8-manifest-and-schema) · [9](#9-installation-handshake-and-spawning) |
| D07 | Prose defaults trust to `untrusted`. Go only applies namespace and launch defaults. JSON Schema annotations do not populate a Go object. | [8](#8-manifest-and-schema) · [12](#12-trust-risk-and-permissions) |
| D08 | The security page names `permissions.yaml`; grants actually travel through the hub's state API as YAML content stored under a `.persist` filename. | [12](#12-trust-risk-and-permissions) |
| D09 | Developer trust is described mainly as a binary exception. Registry construction marks **both** the manifest and binary as developer-managed. | [9](#9-installation-handshake-and-spawning) |
| D10 | A role is mentioned in the spec or accepted in the schema, but that doesn't establish a working service. `test` and `health` are especially easy to overstate. | [7](#7-the-seven-roles) |
| D11 | “All messages” suggests a complete witness record. Witness delivery is best-effort and can drop copies. | [7](#7-the-seven-roles) |
| D12 | The protocol describes topic permissions and also says topic risk is not implemented. The subscription command and the selected topic are distinct subjects. | [4](#4-broadcast-and-subscriptions) · [12](#12-trust-risk-and-permissions) |
| D13 | Error/module lists omit active values including `Mycelium`, `Pipe` and `NodePool`. Some examples use a different hub identity. | [11](#11-errors-and-their-audience) |
| D14 | The spec gives examples of several delivery hooks but no attachment or ordering contract. | [6](#6-guard-and-mutate) |

### Evidence and scope

| Local root | Revision reviewed | Shorthand below |
|---|---|---|
| `/home/mh/dev/spore-os-protocol/versions/v0d3/` | `1aff975` | `spec/` |
| `/home/mh/dev/spore-os/spored/` | `d2b17c8` plus local watch wiring in `internal/mycelium/mycelium.go` and untracked `watching.go` | `hub/` |
| `/home/mh/dev/spore-client-libs/` | `a24ecb7` | `libs/` |
| `/home/mh/dev/spore-core-nodes/` | `ef7fdfc` | `core/` |

In implementation references, `M/` means `hub/internal/mycelium/`. Other short source references like `node/node.go` or `permission/allowance.go` are relative to `hub/internal/`. Function names are better locators than line numbers after an edit. All checks were local. No production policy, live service change, remote service, or network access is needed to read this.

**Evidence labels:** *Implemented* means I traced an active path. *Tested* means there is a focused test and the relevant local package ran, unless a build constraint is called out. *Partial* means components or cases differ. *Proposal* means the spec itself defers the contract. *Not found* means absent in the inspected path, not a claim about every branch or product. I did not run a real cross-platform installation, certify every external node, or treat a unit-test pass as proof that all protocol sentences are true.

## 1. Which implementation counts

### 1.1 Status by component

`OVERVIEW.md` calls Spore local-first IPC. That matches the inspected hub. It also lists five APIs next to each other. The following qualification identifies Watch, Guard and Mutate as intended behavior.

| Operation | Declaration | Parser or client | Active hub | Status in this checkout |
|---|---|---|---|---|
| Call / reply | `api` | Yes | Resolution, authorization, correlation, replies | Implemented |
| Broadcast | `topics` plus subscribe/unsubscribe APIs | Yes | Publisher check and current subscriber delivery | Implemented, policy details incomplete |
| Watch | `watches` in schema | Four frame types and ordinary attach response | Local prefix branch; no working attachment lifecycle | Client prototype |
| Guard | Example only | An ordinary call can express a check | Existing permission layer, no general guard binding | Proposal |
| Mutate | Example only | An ordinary call can express a transformation | Built-in rewrites, no registered transform chain | Proposal |

The word **implemented** here doesn't imply identical validation across all entry points. There are at least four layers: the manifest/schema, the shared parser, the hub/router, and endpoint behavior. A statement such as “Spore accepts this” needs a subject.

### 1.2 The route to read first

`hub/hub.go:37` constructs Mycelium, the node pool, persistence, the registry and a hint handler. It initializes events, opens the components, loads the hub manifest, loads permissions, starts listening and loads the registry. The active routing evidence comes from that chain. An older-looking method in `internal/bus` is not evidence that the running hub calls it.

```text
transport connects -> node pool selects installed identity -> node verifies -> OK
node reader -> Message.Notify -> Mycelium.OnMessage
  -> classify hint / pipe / watch / witness / publish / response / request
  -> resolve target + original requester -> Allowance.Can
  -> map handle -> Request.Notify keyed by resolved command
  -> node writer adds cast OR internal API handles it
provider response -> Message.Notify -> expected-responder check
  -> optional field assembly -> consume handle
  -> pending waiter OR Response.Notify keyed by destination
  -> node response writer adds capture
```

`event/dispatcher.go` defines which event uses which key. `event/simple.go:63` and `event/complex.go` run their subscriber callbacks inline after copying the list. Some handlers explicitly start goroutines, but notification itself is not a work queue. This distinction explains both why an in-memory test can answer immediately and why a future remote guard must not hold up the inbound reader.

### 1.3 Four representations of a single operation

Suppose a manifest has `id: com.example.clock` and an API entry named `get_time`. Assuming the suffix is unique:

```text
caller wire          clock.get_time timezone=UTC ~h1
router context       command=com.example.clock.get_time, node=com.example.clock
provider wire        clock.get_time timezone=UTC ~h1 cast=com.example.panel
possible reply       ~h1:clock.get_time time="08:00" ok
caller sees          ~h1:clock.get_time time="08:00" ok capture=com.example.clock
```

This is an illustrative normal call. The hub does **not** universally rewrite the user's command token into its full name; the router context does contain the resolved name. See `M/mycelium.go:318`, `event/message/request_event.go`, `node/request_node/request_node.go` and `node/response_node/response_node.go`. Raw and I/O shaping are special cases. This matters for:

- granting access or attaching a rule: use canonical identity;
- rendering an error: preserve the appropriate caller-facing spelling;
- testing provider dispatch: examine `ctx.Command()` as well as the wire;
- implementing an SDK: don't assume the short name identifies a unique provider for all time.

## 2. Requests and final replies

### 2.1 What a request means

`REQUEST.md` promises one logical response even for commands without outputs. `GRAMMAR.md` gives the shape `capability [key=value ...] [flag ...] ~handle`. Internally calls with no data still need a completion. A stream is multiple frames associated with that same logical operation; a broadcast is not an operation awaiting completion.

The router's implementation is broader than the simplest grammar example. `M/util_request.go` scans for a top-level handle while tracking quotes and structures. Existing examples and tests put `~h` before additional arguments. `M/ai_reserved_fields_test.go::TestRequestHandleSkipsQuotedMultilineContent` proves why a naive search for `~` would be wrong.

### 2.2 How a capability is found

`M/commandMap.go` builds registrations from the manifest ID and local name. `commandAbbreviations` generates every suffix beginning at a dot boundary. `retrieveNodeAndFqName` accepts exactly one candidate. It is not arbitrary substring matching and there is no general last-installed-wins rule for an ambiguous abbreviation.

```text
installed: com.example.clock.get_time
accepted if unique: com.example.clock.get_time, example.clock.get_time,
                    clock.get_time, get_time

also installed: org.other.clock.get_time
ambiguous now: clock.get_time, get_time
still specific: example.clock.get_time, other.clock.get_time
```

Two subtleties:

1. A manifest entry `clock.get_time` under `com.example.clock` constructs `com.example.clock.clock.get_time`. `MANIFEST.md` uses that combination. The shorter wire example may still work because it is a suffix, which conceals the difference in the string required by policy and documentation.
2. The lookup checks the candidate list, not merely “does this token look qualified?” A name that is also a suffix of another registered name needs an explicit precedence rule. Do not promise that dots alone mean absolute addressing.

`M/ai_withdrawal_test.go` tests ambiguous candidates, withdrawal and collisions within one manifest. `M/ai_raw_routing_test.go` exercises overlap with raw addresses. **Document the resolution algorithm once** and point Raw, Hint, permission requests and pipe descriptions at it, noting their exceptions.

### 2.3 A handle has an owner and a lifetime

`M/handleMap.go` stores the full origin and expected responder, keyed by the handle string. The map belongs to the router, not a connection. This supports the global-collision language. Handle creation can fail even when two different clients chose the same token. Client authors should choose distinct request IDs rather than assuming a process-local counter is globally unique.

| Route | Reservation | Observed collision result |
|---|---|---|
| Direct `OnMessage` | After resolution and permission, before publication | `Collision.Mycelium` |
| `OnSynchronizedRequest` | Same sequence | `Collision.Mycelium` |
| Pipe | Outer reservation early, separate generated stage handles | `HandleInUse.Pipe` for outer conflict |
| Hint | Reserves caller handle; separate provider handle if needed | `HandleInUse.Mycelium` |
| Watch | Intended to outlive successful attach | No complete hub lifecycle to evaluate |

`M/mycelium.go:335`, `M/mycelium.go:448`, `M/pipe.go::startPipe`, `M/util_hint.go::handleHint`. Do not confuse this with `Collision.Pipe` when forwarding would duplicate an explicit input. That is a different user problem.

### 2.4 Who can answer, and where the answer goes

`checkHandle` and `consumeHandle` qualify the responder. The hub can also generate a terminal error on a provider route. The empty responder associated with a pipe's outer handle is not an ordinary endpoint. These are tested in `M/ai_handle_responder_test.go`. A response for a provider is not accepted merely because some operation happens to use that handle.

For a delegated `actor:caller`, distinguish:

| Fact | Value |
|---|---|
| Raw cast forwarded on an ordinary delegated call | `actor:caller` |
| Requester for ordinary permission | `caller` |
| Destination for live stream frames | `caller` |
| Final response actor | `actor`, or an internal pending consumer for a synchronized call |
| `capture` at a real caller writer | Identity associated with the response, often the provider; hub for a hub-authored rejection |

`M/util.go::deconstructOrigin`, `event/message/request_event.go`, `M/handleMap.go::getRequester` and `consumeHandle`, `M/ai_delegated_routing_test.go`. This distinction is important enough to deserve a normative example. It is easy to implement final reply routing correctly and still send progress to the wrong participant.

### 2.5 A response obligation is not an exactly-once transport guarantee

`M/mycelium.go::awaitRequest` installs a pending waiter before request publication and deletes the mapping after timeout. The ordinary direct route publishes and returns without entering that function. `M/handleMap.go` contains no deadline field. In the inspected router I found topic disconnect handling but not an equivalent universal sweep of outstanding direct requests and open stream state. I would **not** claim automatic completion of every outstanding call after disconnect from the available evidence.

That is a lifecycle question, not a reason to remove the one-reply rule. Separate four things:

1. **Provider duty:** produce one success or error completion for each accepted call.
2. **Hub duty:** route at most one accepted terminal response to the appropriate owner and determine the terminal fate of abandoned state.
3. **Client experience:** a local wait can fail without any terminal wire response arriving.
4. **Operation outcome:** a timeout proves the observer did not receive a timely result. It does not prove the provider did no work.

`libs/spore_go/client.go:109` already distinguishes a successful result, a protocol rejection and a Go error for a failed wait/send/parse. This is a good model for the prose. `SendRequestAndWait` requires an active listener on another goroutine and is not intended for calls from that listener's own handler. Blocking calls are therefore not wholly missing; the open design problem is **where blocking is supported and how to compose nested interactions**.

**Untested conformance case:** accept a read, start progress, then have the test provider end its connection without a final frame. Write down what becomes of the direct handle, the stream entry, any waiter, and any visible error. Repeat for the final pipe stage. Choose the desired contract before assigning a public error code. Do not claim these scenarios passed because normal success tests passed.

### 2.6 Success, rejection and cancellation

`ok cancelled` is successful cancellation, not the same as a provider error or a client's wait expiring. Go cancellation serialization has a focused test in `libs/spore_go/response/ai_cancellation_test.go`. `M/pipe.go` stops on either `error` or `cancelled` and returns the stage's result under the caller's handle.

The shared parser validator at `libs/parser/source/parser.cpp:550` checks presence of success or error, rejects simultaneous success and error, and requires `code` and `what` for errors. The active direct router performs targeted handle, origin, stream and reserved-field checks; it does **not** call that complete validator as a universal incoming response gate. `runPipe` does validate parsed stage responses. Keep the validity rule, but name the layer responsible. A successful route lookup isn't a claim that every leaf of a message has been validated.

## 3. Arguments streams and pipes

### 3.1 The line is the frame, not the value

`node/node.go::readMessage` reads to LF, removes LF and a preceding CR, skips whitespace-only lines and delivers the remaining line. The protocol's multiline value is represented by escapes inside one frame. `docs/DEVELOPMENT.md` in the hub repo agrees. The most useful example for a new client author is a round trip:

```text
Application value:  a, then an actual newline, then b
Wire:               save text="a\nb" ~h
Parsed value:       a, then an actual newline, then b
Literal sequence:   save text="a\\nb" ~h
```

`libs/parser` is the shared native parser. `cparser/cparser.go::Parse` and `ParseAndValidate` deliberately differ: partial pipe stages may not yet have inherited arguments or a valid stage handle. Parsed Go arguments are a string map, flags a slice. `cparser/ai_escaping_test.go` covers decoded values. The outputs of parsing are semantic values, not a lossless syntax tree. You cannot recover whitespace, original quoting, field order or repeated occurrences from a map alone.

**Round-trip behavior:** `utilities/out/pair.go` escapes backslashes, quotes, tabs and line breaks. `ParsedMessage.Stringify` is not a general purpose lossless round trip. The pipe implementation keeps original field text when forwarding.

### 3.2 Values, flags and shape

`GRAMMAR.md` allows booleans, arrays, objects and quoted text. `MANIFEST.md` calls type names advisory. Do not conflate `enabled` with `enabled=true`: flags are bare tokens; `enabled=false` is an explicit argument. Nor is an absent field equivalent to an empty string. The difference matters for optional inputs, shell prompts, and any guard that depends on something the provider also interprets.

**Under-specified:** repeated names on ordinary inputs, a flag and an argument sharing a name, and whether semantic equality or raw spelling matters to an intermediary. Pipes explicitly reject particular collisions. Raw explicitly defines first-handle/last-cwd behavior. Do not extrapolate either special rule to all ordinary requests.

### 3.3 Streams are one result with two views

The opening frame declares one or more fields. A chunk belongs to a field, not a second invocation. A field close is not a request completion. The provider produces frames and one final status; the hub assembles completed fields. The role determines who can see the live view, not whether the final value exists.

```text
provider -> hub     ~r:build summary="demo" out=<< err=<<
provider -> hub     ~r:out<< first\n
provider -> hub     ~r:err<< //working
provider -> hub     ~r:out<< second
provider -> hub     ~r:err>>
provider -> hub     ~r:out>>
provider -> hub     ~r:build ok

logical result      summary=demo, out="first\nsecond", err="", ok
```

`M/util_stream.go::extractStreamInfo` identifies frames by the header or top-level opening fields. `M/streamMap.go::appendChunk` excludes chunks whose payload starts with `//` from assembly, while still returning a destination for live delivery. It decodes escaped backslash, newline, CR and tab. The separator after `<<` is significant; additional spaces are data. `M/ai_stream_map_test.go::TestStreamResponseAssemblesPayload` covers spaces, empty chunks, quoted marker text, escapes and a literal pipe.

`M/streamMap.go::completeHandle` combines the opening metadata with assembled fields and terminal status. The provider should **not resend** the aggregate on the completion line. `node/role_node/stream_node.go` targets live frames using the selected requester and writes raw stream data. A normal response later goes through the response writer. Do not assume every frame carries a `capture=` or is an independent successful reply.

### 3.4 Stream behaviors and test evidence

| Situation | Current behavior or evidence |
|---|---|
| Several fields interleave | Each has its own body and completion bit. |
| Empty field | Can complete with an empty string. |
| Working chunk | Visible live but omitted from the assembled body. |
| Successful final status while a field is open | Invalid completion, hub-generated failure in focused tests. |
| Ordinary provider error with unfinished fields | Unfinished fields omitted; completed fields may survive. |
| Already invalid frame sequence followed by provider error | Existing error can survive without streamed fields. |
| Bad opening | A focused test expects the request handle not to be consumed. |
| Downstream pipe | Awaits completed response before forwarding fields. |

Read `TestStreamErrorOmitsUnfinishedFields`, `TestInvalidStreamCompletionFailsRequest`, `TestBadStreamFramePreservesNodeErrorWithoutStreamedFields`, `TestPipeWaitsForStreamCompletion`, and `M/ai_util_stream_test.go::TestMalformedStreamOpeningDoesNotConsumeHandle`.

The current data structure stores bodies as strings and appends decoded chunks. Semantically this is live delivery **plus retained aggregation**. This is not a contract for terminal I/O, unlimited retention or subscription replay.

### 3.5 Pipes are staged calls, not shell file descriptors

The critical implementation is `M/pipe.go::runPipe`. A useful mental debugger:

1. Reserve the caller's handle for the whole sequence. Only the first stage can supply one.
2. Parse a stage in partial mode; separate its timeout option from fields to deliver.
3. If there is an earlier result, get this destination's declared input names from the command map. Keep eligible fields and flags. Do not forward protocol bookkeeping.
4. Reject a forwarded field that duplicates an explicit input. This is **not** last-writer-wins.
5. Generate a stage handle, validate the complete stage and submit a synchronized request. This runs ordinary authorization on the resolved operation.
6. Validate the response. Stop on error or cancellation. Otherwise process the next stage.
7. Return one result under the caller's handle. The returned subject can be the stage that stopped, not the command the user typed first.

```text
caller:             read ~outer | write mode=append | finish
read result:        path="two words.md" ignored=7 enabled ok
write declares:     path, enabled, mode
effective write:    write mode=append path="two words.md" enabled ~generated
write result:       ok cancelled
caller result:      ~outer:write ok cancelled ...    (illustrative spelling)
finish:             never invoked
```

The first two stages would carry `SPORE.pipe:<caller>` if invoked as intermediate stages; the final stage uses the original caller. The cancellation here prevents the last call. Wire order and exact returned subject spelling depend on provider output. `TestPipeForwardsMatchingFieldsAndPreservesWireValues` and `TestPipeStopsOnFailureCancellationAndDuplicate` are particularly good executable descriptions.

**Compatibility consequence:** manifest input declarations are advisory for value typing but operational for composition. Adding an input named `path` can change a pipe even with no provider code change. Removing it may stop data arriving.

### 3.6 Timeouts and policy

`M/mycelium.go` sets a 12-second pending default. `M/pipe.go::pipeTimeout` maps omitted timeout to default, `false` to an unbounded wait, numeric `0` to a positive one-nanosecond interval, and positive integers to seconds. Negative, invalid and overflowing values are rejected. `utilities/await/await.go::WaitForTimeout` interprets a nonpositive Go duration as no timer. A wire zero and a Go zero are not equivalent.

The timer protects the pending wait, not every phase from receiving the original wire through all earlier work. There is no general statement here that the provider is interrupted. Don't promise a single wall-clock budget for a multi-stage pipe. Add a table and specify a later total-deadline option separately if wanted.

**D01:** the end of `GRAMMAR.md` says protected operations check the actor. Both active request paths send `requester` to `Allowance.Can`. Its protected branch compares that identity with `dev.sporeos.SPORE`. `M/ai_hyphae_routing_test.go::TestProtectedCallsAreLimitedToHubInternalRequests` covers delegated and direct cases, including a protected capability unrelated to Hyphae. A router acting on behalf of an application does not turn that application into the hub.

## 4. Broadcast and subscriptions

### 4.1 Two operations, two response contracts

The implementation largely matches `BROADCAST.md`. A subscription is a **request** about future delivery. Publication is a **one-way message**. The spec describes the latter well but leaves readers to discover the former in the hub manifest or client guide.

```text
listener -> hub      dev.sporeos.SPORE.topic.subscribe topic=clock.ticked ~s
hub -> listener      ~s:dev.sporeos.SPORE.topic.subscribe ok capture=dev.sporeos.SPORE
clock -> hub         publish clock.ticked time="08:00"
hub -> listener      publish clock.ticked time="08:00" cast=com.example.clock
listener -> hub      dev.sporeos.SPORE.topic.unsubscribe topic=clock.ticked ~u
```

The example assumes unique topic resolution and granted access. Record the unsubscribe acknowledgement too when making a fixture. There is **no** publish acknowledgement. `hub/spored.manifest.spore.yaml:107`, `M/topics.go::OnRequest`, `M/mycelium.go` publish branch and `node/broadcast_node/broadcast_node.go` establish these different shapes.

### 4.2 Ownership, delivery and lack of subscribers

`M/topics.go::OnManifestAnnouncement` indexes owner and suffixes. `retrieveSubs` resolves one candidate, checks the owner against the actual origin and snapshots the subscriber slice. Events target subscriber IDs. `OnNodeDisconnection` removes the disconnecting node from subscriber lists, agreeing with the reconnect rule. A user must subscribe again; this is not a durable queue.

Two edge cases deserve explicit policy:

- **Declared but never subscribed** versus **previously subscribed, now empty**. The code distinguishes a missing map entry and an empty slice. The announcement path sets up owner and abbreviations, not an empty subscriber list for every topic. `TestRetrieveSubsReportsMissingTopicEntry` and `TestRetrieveSubsAllowsEmptySubscriberList` preserve the distinction. Neither sends a reply, but diagnostics differ.
- **Provider withdrawal vs subscriber disconnect.** The withdrawal path removes a publisher and its abbreviation candidates; the disconnect path removes subscriber identities. Those are different actions. Specify whether a still-connected listener's interest survives withdrawal and re-announcement of the same topic. Test subscriber reconnect separately from provider restart.

`M/topics.go` also treats duplicate subscriptions and unsubscribing when not subscribed as failure. The handler uses an error response rather than silently succeeding. That is observable in reconnect code. Decide whether idempotence is desirable before client authors build retries around it.

### 4.3 No-reply contradiction

`ERRORS.md` says other publishers receive `RouteNotAllowed`. The broadcast reference promises no reply. `M/topics.go::retrieveSubs` reports a `NotPermitted` witness error for incorrect ownership and returns no subscriber list. The publish path returns without emitting a response. The error name is not in `utilities/error/types.go` or the document's own table.

### 4.4 Topic scope is not command scope

The subscribe API is a normal resolved capability. Its argument names a different resource whose abbreviation is resolved inside `topicSubscribe`. A grant for the API, permission for a particular topic and authorization to publish are three different questions. `SECURITY.md` mentions topic permits and separately defers topic risk. Section 12 distinguishes the parts demonstrated today from the policy still to design.

## 5. Watch

### 5.1 The current state is unusually split across repos

| Layer | Evidence | What it proves |
|---|---|---|
| Written behavior | `spec/WATCH.md` | Attach can succeed without ending the relationship; emit, detach and end are distinct. Syntax provisional. |
| Manifest contract | `spec/MANIFEST.md`, schema `watch_entry` | An author can describe an attachment and event outputs. |
| Shared parser | `libs/parser/include/spore_parser.h`, `libs/parser/source/parser.cpp:361`, `libs/parser/test/ai_watch_test.cpp` | Four watch types are recognized, with frame-specific requirements. |
| C client | `libs/spore_c/source/watch.cpp`, `client.cpp:506`, `spore_c.cpp` | Builders and dispatch exist; the client can participate in mock exchanges. |
| Go client | `libs/spore_go/watch.go`, `watch/watch.go`, `ai_watch_test.go` | Send, accept, reject and receive helpers exist. Builder tests run in the ordinary suite. |
| Go hub declaration | `manifest/manifest.go::Manifest` | `Api`, `Topics`, `Permissions` are present; no `Watches` field. |
| Hub routing | Local `M/mycelium.go:108`, `M/watching.go:21` | A prefix branch reaches empty attach/detach branches. No operational emit/end lifecycle there. |

This is a **prototype**, not a broken stable v0d3 guarantee. The useful surprise is how far the client side already went. Don't start by adding another grammar. Establish the joint contract between manifest loading, caller, hub and provider. An SDK integration test with a synthetic peer is not a test against `spored`.

### 5.2 The one change an ordinary reply cannot express by itself

An ordinary `ok` leads to `consumeHandle`. For a watch, successful attachment is an acknowledgement **and the start of a still-live relationship**. A rejected attachment is terminal. A quiet watch must not inherit a normal response timeout after acceptance.

```text
pending attach -- rejection --> closed
               -- ok --------> active -- emit --> active
                                   -- detach --> stopping -- end --> closed
                                   -- provider end ----------------> closed
```

Two independent receipts are useful: “your selection was accepted” and “there will be no more events.” That is why treating detach as immediate terminal success is not equivalent to the current example. End may itself carry the last event. An alarm can be a single terminal event, no preceding emit required.

### 5.3 Decisions before calling this ready

- Which binding owns a handle after acknowledgement, and how does that reservation interact with other request types?
- Can the caller withdraw while attach is pending? What if provider end and detach cross?
- Is an emit observed after detach but before end legal? Is a second detach idempotent?
- Which side receives a terminal notification on provider disconnect? What cleanup occurs if the requester has already disappeared?
- Is a quiet watch indefinitely valid? Distinguish an attach deadline, an optional lease and a detach acknowledgement deadline.
- Which fields are described by `outputs`: ordinary emit, terminal event, both, or the attach reply too?
- Does a policy change affect only new attachments, or existing event delivery as well?

Minimum conformance fixture: two independently selected watches, another ordinary request that completes while both are quiet, one user detach, one provider end, and subsequent reuse of both released handles. Include a declined attach as the cheapest failure case. Keep the client's existing `AcceptWatch`/`RejectWatch` API in the test loop.

## 6. Guard and Mutate

### 6.1 Guard is proposed behavior, not a synonym for existing grants

`permission/allowance.go` implements an identity/capability authorization step with explicit grant, risk, prompt and temporary-permit logic. It does not establish a user-configurable, ordered list of per-delivery conditions. The inspected active route had the ordinary checks at `M/mycelium.go:329` and `:442`, no generic guard registry. The Guard walkthrough's example helper is a proposed change, not evidence of implementation.

`GUARD.md` demonstrates `allowed=false ok`. This is coherent if `ok` describes the **check call** and `allowed` describes the **original operation**. Explicitly distinguish negative verdict, unavailable check, malformed answer, and cancellation. They can all stop delivery without becoming indistinguishable in diagnostics.

The example's `NotPermitted.Policy` is a proposed public spelling, not evidence that the currently running hub emits this for guards. `Policy` exists in the module constants, but existing route denials commonly use `Mycelium`.

### 6.2 Fixed transformations versus registered Mutate handlers

`MUTATE.md` uses a temperature conversion. The code already performs transformations: raw wrapping, I/O qualification, pipe forwarding, removal of the request-permission flag, stream assembly and writer injection of identity metadata. They are fixed operations owned by specific layers. None establishes a registered third-party transformation chain.

## 7. The seven roles

`ROLES.md` uses one word for several different mechanisms. A role can identify an endpoint for ordinary calls, opt into receiving additional frames, change how an address is parsed, or reserve a future participation model. A simple “roles supported: yes” test won't cover these cases.

### 7.1 I/O — a selection rule plus an ordinary call

`M/ioMap.go` indexes commands beginning `io.` for manifests declaring the `io` role. `M/mycelium.go` has parallel selection in the normal and synchronized routes. For an unqualified `io.confirm`, check the original requester's own implementation first, then `dev.sporeos.shell`. If neither advertises it, the code proceeds through ordinary command resolution rather than manufacturing an affirmative response.

| Input | Relevant routing fact |
|---|---|
| `io.confirm` from a caller implementing it | May select the caller's own qualified endpoint. |
| `io.confirm` from `SPORE.pipe:caller` | Preference belongs to `caller`, not the pipe actor. |
| `dev.sporeos.shell.io.confirm` | Already names a specific provider. Not the same as generic I/O selection. |
| `request.permission` on an ungranted call | The permission handler explicitly asks the shell in the reviewed implementation. No automatic fallback to another UI. |

See `TestSynchronizedIOUsesOriginalRequester`, `TestAsynchronousIOUsesOriginalRequester` and `TestPermissionRequestDoesNotFallBackWithoutShell`. The distinction is practically important: giving an app a custom UI does not mean that it supplies the approval UI for its own capability request.

**Documentation discrepancies:** `REQUEST.md` links to `ROLES.md#confirmations`, but the document has an I/O heading, not a Confirmations heading. The `io.confirm` entry in `hub/spored.manifest.spore.yaml:235` currently describes both `yes` and `no` as confirmation. The two core manifests for `spore` and `spore-shell` declare I/O and stream roles. The hub manifest also lists `io.confirm`; I did not identify a matching ordinary internal handler for `dev.sporeos.SPORE.io.confirm` in the inspected handlers.

I/O is not evidence of stdin, stdout and stderr forwarding. A prompt has a discrete answer. A streamed field has one completed value. An interactive process has ongoing input, output, cancellation and terminal-state semantics. Those are three different contracts.

### 7.2 Stream — delivery selection, not permission to produce

`node/role_node/stream_node.go::Open` subscribes a manifest carrying `stream`. `OnStream` filters by `Selected()` and uses `WriteRaw`. `M/mycelium.go` chooses the requester via the handle. The provider can produce a streaming response; the receiving role is what makes progress visible in addition to the eventual assembled reply.

`core/spore/main.go:98` and `core/spore-shell/main.go:1267` install live handlers alongside final response handling. `libs/spore_go/ai_stream_integration_test.go` tests informational events and ordering. The tagged socket-pair tests actually ran here. They prove the client distinction; the separate hub assembly tests establish the routing half.

**Observable consequence:** if an endpoint displays progressive content and then prints the full final field, it can display the same result twice.

### 7.3 Raw — the most precisely documented unusual route

`M/rawMap.go` indexes raw-role node addresses and abbreviations. `M/mycelium.go` consults that map before deciding whether `|` is a hub pipe. `M/util_raw.go::splitRequestText` scans top-level tokens, takes the first handle, takes the last valid `cwd`, removes those metadata tokens and preserves the other text. `shapeRawRequest` encodes `raw=` safely for the wire. The request then travels through ordinary lookup and permission.

```text
input:     git ~g status cwd="/Work/my repo" --short
effective: <resolved-raw-id> raw="status --short" cwd="/Work/my repo" ~g
```

Inside quoted, nested or raw application data, punctuation is not necessarily routing metadata. `TestShapeRawRequestMetadata` and `TestRawRequestShapesBodyAndUsesNormalRouting` are stronger references than an informal suggestion to split on spaces. `TestRawAddressWithdrawalAndCollision` covers life after an address disappears.

**Boundary:** a `|` in the payload of a raw-role address belongs to that application, not automatically to the hub. The current raw metadata convention alone doesn't imply that a spawned process adopted the supplied working directory.

### 7.4 Hint — more implementation than specification

`M/util_hint.go` handles `?` before normal execution. It extracts the handle and optional `cwd`, retains the full body, identifies the last pipe stage for matching and gets local manifest guidance via `Hint.Notify`. With an empty body it can return a sorted node list. `M/hintMap.go` first recognizes exact node IDs and also considers uniquely matching registered subjects. Ambiguity can yield no provider selection. `ROLES.md` deliberately leaves matching open.

For a matching role provider, the hub creates a different handle, builds `<node-id>.hint`, sends `body=` and optionally `cwd=`, and uses a delegated `SPORE.hub:<requester>` cast. The current provider timeout is 500 ms. It checks the reply identity, subject, handle and completion status. A provider failure need not make local help fail. Read `M/ai_dynamic_hint_test.go` and `M/ai_provider_hint_text_test.go`.

Two easy misreadings:

- A provider's implicit `.hint` endpoint is not an ordinary command that users are meant to call directly. See `M/commandMap.go::OnManifestAnnouncement` and the request handler's delegated hint check.
- The machinery still gathers suggestions, but `M/util_hint.go::finish` explicitly omits the suggestions array in this snapshot. A provider response containing only suggestions can lead to `~h:hint ok` without visible suggestions. Text and format have separate coverage. The schema comment saying Hint is not implemented is stale in the other direction.

### 7.5 Test and Health — two reserved ideas, not one feature

The schema accepts both role names. The role document explicitly leaves the test-manifest format and health probe syntax open. I found no general manifest-driven test runner or health aggregation path in the active router/node role handlers. Existing `ai_*_test.go` files prove implementation behavior; they are not a runtime role. A connected socket and a `READY` event are not demonstrations of end-to-end health.

Keep the future questions separate:

| Question | Appropriate mechanism |
|---|---|
| Does this node currently have a connection? | Connection state. |
| Has it finished setup for the triggering lazy call? | `READY` and the lazy-launch waiter. |
| Can it perform its own local check? | A bounded self-check, with pass/fail/no reply distinguished. |
| Do several nodes work together? | A scenario with defined participants, inputs and observable outcomes. |

For alias, a health check might confirm its configuration can be read. A scenario might resolve a named fixture and compare the resulting structured command **without executing it**. That gives you a useful test role without requiring a health check to perform arbitrary work.

### 7.6 Witness — best-effort observation, not guaranteed replay

`event/witness/witness_event.go` defines `spore.incoming`, `spore.outgoing`, `spore.event`, `spore.error`, `spore.node` and Unix-millisecond timestamps. `node/witness_node/witness_node.go` subscribes only if the manifest has the role. The delivery envelope contains `body`, an event-type flag, `spore.time`, and a direction-specific `from`, `to` or `at`. Node-emitted witness input and the copy seen by another witness are not the same wire shape.

The worker has a per-session channel of 128 entries. Enqueue is nonblocking; when full, the handler increments a drop counter. Disconnect can report the count. `node/writer.go` distinguishes `WriteMessage`, which participates in outgoing observation, from `WriteRaw`, used for some specialized traffic including the witness copy itself and live stream delivery. It would be wrong to infer one incoming plus one outgoing witness copy for every transport frame.

`core/spore-witness/main.go:35` and `core/spore-log/main.go:139` are consumers. Neither can recover a message that was never delivered. If the logger later offers retrieval, define “replay” as replay of the **recorded observations**, not reconstruction of an authoritative transaction history. If loss visibility matters, propose a gap counter or explicit drop notice separately.

**D11:** the statement “all messages and events” does not distinguish selection for delivery from receipt. A witness copy does not acknowledge the observed operation. The current envelope uses single quotes around `body`.

## 8. Manifest and schema

### 8.1 Three contracts that are currently easy to confuse

1. **The reference** says what the author ought to write.
2. **The draft-07 schema** answers whether a document conforms to the authoring shape.
3. **The Go loader** decodes a particular model, supplies particular defaults and applies selected semantic checks.

`manifestloader/loader.go::Load` obtains text locally or through Hyphae. `manifest/manifest.go::LoadContent` calls `yaml.Unmarshal`, applies namespace and launch defaults, validates namespace and reserved language, then announces through a once-only notifier where present. I did not see a draft-07 validation step there. Installation additionally checks node identity, application availability and registration. Don't equate a successful YAML load with a fully valid installed node.

### 8.2 Root field audit

| Field | Reference / schema | Inspected implementation and consequence |
|---|---|---|
| `id` | Required, reverse-domain style; no colon. | A string; Go rejects `:` and `SPORE.` prefix in reserved validation. Schema pattern excludes colon but doesn't express a complete reverse-domain convention. |
| `name`, `description` | Required strings. | Retained and used for hints; nonempty presence isn't comprehensively checked in `LoadContent`. |
| `app` | Required invocation; schema examples include `python -m myclock` and `node app.js`. | `GetBinaryPath()` joins the manifest directory and `App`, cleans it and applies executable-path handling. Installation checks a file. Spore-space spawn uses `exec.Command(binary)` with one path, not an argument vector. |
| `schema` | Required; draft-07 document accepts `SPORE/v0d1`, `v0d2`, `v0d3`. | Retained as a string. No version-specific parser selection or migration in the reviewed `LoadContent`. A declared schema version is not protocol negotiation. |
| `version` | Optional three-number API string. | Stored separately from schema. Don't infer wire compatibility from the application version. |
| `trust` | Optional; prose default `untrusted`; enum includes five values. | `applyDefaults` sets no trust field. Omitted trust stays the Go zero value there. Lack of a special branch is not the same as explicitly normalized `untrusted`. |
| `launch` | Default `manual`; `auto`, `lazy`, `manual`. | Missing or empty gets `Manual`. `Single.Autostart` and the request handler implement separate auto and lazy paths. The loader's explicit namespace validation is not a full launch enum validator. |
| `namespace` | Default `hyphae`, alternative `spore`. | Default and explicit validation present; affects spawn path. |
| `roles` | Seven strings. | Decoded as strings; particular components look for the roles they implement. Enum acceptance alone doesn't activate an unimplemented role. |
| `api` | Structured command declarations. | Used for dispatch, abbreviations, ordinary risk registration, input-name matching and hints. |
| `topics` | Structured publication declarations. | Owner, abbreviation and risk metadata registration; subscription is runtime state, not this list. |
| `watches` | Declared with default `[]`. | No corresponding field in the inspected Go `Manifest`. A document may describe a relationship that the hub cannot announce. |
| `permissions` | Requested capability names and reasons. | Used during install. A refusal is not a prerequisite failure. See section 12. |
| `notes` | Root array permitted. | No root `Notes` field in the inspected struct. Don't expect round-trip retention. |
| `witness` | Not part of the strict root schema. | The Go model still has a `Witness bool`; the active witness handler selects the role via `roles`. Treat the old field as a compatibility question, not a second recommended syntax. |

The schema sets `additionalProperties: false` in several objects. The active Go path uses ordinary unmarshalling, not an equivalent strict unknown-key check. This is especially confusing for fields that are **valid in the schema but absent from Go**, such as `watches` or root notes. Simply switching to a strict decoder before aligning the model could reject documents the published schema invites users to write.

### 8.3 Nested definitions

| Definition | Required shape | Runtime observations |
|---|---|---|
| `api_entry` | `name`, `description`, `usage`, `risk`; optional inputs, outputs, notes | `Command` models those fields. Usage feeds guidance; declared inputs drive pipe forwarding. |
| `topic_entry` | Same core fields; outputs, notes, no inputs | `Topic` retains these, but publication isn't a general value-coercion engine. |
| `watch_entry` | `name`, `description`, `risk`, optional inputs/outputs; no required usage | No equivalent hub declaration model in this checkout. |
| `input` | `name`, `type`, `description`; optional `required` and `notes` | Go retains `Required` but not nested notes. A declared required input is not proof a generic router checked it. |
| `output` | `name`, `type`, `description`, optional notes | Go retains the first three. |
| `risk` | Six values | Go defines the six. Explicit protected/admin branch behavior differs from broad risk-grid policy. |
| `capability_entry` | Requested `name` and array of `reasons` | Go `Permission` matches nominal shape. The capability string needs a canonical naming rule. |

The prose says a flag should not be required. The schema describes that expectation but the field type is a string and the shown schema does not make it a cross-field constraint. Decide which statements are author guidance versus validation failures. The same goes for uniqueness of local capability names, meaningful usage arrays and the distinction between missing and explicitly empty collections.

### 8.4 What shipped examples say

I parsed the hub's `spored.manifest.spore.yaml` and four core `*.manifest.spore.yaml` files. For these five I compared root keys and required/extra keys in API, topic and permission entries with the local schema. That **limited shape check** found no missing required or additional keys at those levels. This was not a full JSON Schema run: a draft-07 validator was not available in the inspected environment. It says nothing about every pattern, nested constraint, default or handler.

| Manifest | API version observed | API entries | Relevant note |
|---|---:|---:|---|
| `dev.sporeos.SPORE` | `0.3.0` | 15 | Includes lifecycle, topic, permission, state and I/O declarations. |
| `dev.sporeos.spore` | `0.2.0` | 1 | `io.confirm`, also stream role. |
| `dev.sporeos.shell` | `0.2.0` | 1 | `io.confirm`, also stream role. |
| `dev.sporeos.log` | `0.2.0` | 0 | Witness role; auto launch in Spore namespace. |
| `dev.sporeos.witness` | `0.2.0` | 0 | Witness role. |

All five declare `SPORE/v0d3`; different API versions are not themselves a mismatch. None of these five declares a topic, so this sample cannot validate topic behavior.

One useful spot check: `hub/spored.manifest.spore.yaml:34` describes `node.uninstall`'s `node` input as not required, whereas `nodepool/nodepool.go::OnRequest` returns a missing-argument error when it isn't present. That is a concrete example of a syntactically valid manifest giving misleading guidance. Add a separate **declaration vs handler** review, not merely YAML linting.

### 8.5 Validation cases

Keep three columns per fixture: schema outcome, load outcome, effective model after defaults. For a declaration that should matter operationally, add a fourth: observable route or hint. Start with missing optional fields, notes at each level, unknown fields, supported version identifiers, raw and hint addresses, one watch declaration, and a genuinely executable relative path. A schema-valid input that loses important information is not a full pass.

## 9. Installation handshake and spawning

### 9.1 Three moments, not one

```text
installed             registry knows the identity and launch information
connected             verification completed and the connection was announced
ready                 the application completed setup and sent READY
```

`HANDSHAKE.md` is one of the strongest sections because it already distinguishes the last two. Retain that distinction in client and service docs. In particular `spawn ok` does not promise every startup callback has returned or that a remote service used by the node is healthy.

### 9.2 Installation sequence

`nodepool/nodepool.go::nodeInstall` reads and checksums the manifest, optionally obtaining user-space access via Hyphae; loads the manifest; checks for duplicate identity and an application file; treats system and developer installations separately; works through requested permissions; and sends a registry installation event whose acknowledgement determines success. The installation entry itself is declared `admin` in the hub manifest. The UI for a developer trust choice and the prompts for optional permissions are additional interactions, not all the same confirmation.

`registry/element/element.go::ElementFromManifest` records the manifest and executable information. Standard registry elements carry binary checksum information; developer handling differs as described below. A general installation result does not mean every requested permission was granted. Reinstall currently finds the registered manifest, uninstalls, then attempts a new install. Don't document this as an atomic upgrade or automatic rollback. The store's eventual update semantics are a separate product decision.

### 9.3 Connection flow and framing

1. `hub/hub.go` obtains the listener from `pal.ListenLocal`. Linux, macOS and Windows implementations in `pal/` use the Unix socket family in this source tree. Actual platform behavior outside the current Linux tests was not exercised.
2. `nodepool/nodepool.go::HandleConnection` reads the identifying line with an initial deadline, trims whitespace, rejects the reserved hub identity and unknown nodes with `FAIL ...`, and hands an installed node to its connection handler.
3. `node/node.go::HandleConnection` evaluates manifest and binary verification states. `node/binary.go` contains local process-path and file comparison logic. The user-space branch can require assistance before the successful response. `TestHandshakeWaitsForUserspaceBinaryVerification` and `TestHyphaeDoesNotVerifyItself` cover important boundaries.
4. On success the handler writes `OK`, activates the connection and attaches handler writers before publishing `NodeConnection`. Its listener treats `READY` separately and publishes `NodeReady` only once per connection. `TestReadyLineFiresNodeReadyOncePerConnection` is a useful executable contract.
5. Disconnect tears down connected writers and announces disconnection. Installed identity and handler registration have separate lifetimes. `TestDisconnectKeepsNodeRequestsAvailable` is a useful distinction for lazy calls.

`FAIL` is a handshake line, not a `~handle:... error` response. `READY` is a control line, not a capability call. The application can send setup requests after `OK` but before announcing readiness. This is why demanding readiness for every outbound setup message would be the wrong simplification.

### 9.4 Spawn vs lazy launch

| Action | What carries it | Completion observed in code |
|---|---|---|
| Explicit node spawn | `nodepool.nodeSpawn` registers a per-node waiter before starting the process. | A connection event resolves success; failure notification or timeout is not success. |
| Auto launch | `node.Single.Autostart`, called on registration and reconsidered when Hyphae connects. | Startup attempt according to launch and namespace, not an application self-test. |
| Lazy request to disconnected provider | `node/request_node/request_node.go::OnRequest` starts a node and waits on a local readiness waiter. | Original triggering request is held for `NodeReady`; competing launch attempts have an explicit collision branch. |
| Manual disconnected provider | Same request handler without lazy behavior. | Can produce a connection failure rather than starting automatically. |

The initial identity read, spawn wait and lazy handler's pending timeout are each configured around five seconds in the inspected code. They govern different steps. The synchronized Mycelium default is 12 seconds; none of those values is automatically an end-to-end guarantee. `nodepool/ai_spawn_wait_test.go` includes a real handshake fixture, and `node/request_node/ai_ready_test.go` covers lazy readiness and concurrent activation.

One precision improvement: the current handler tests whether a writer is connected when deciding to enter the lazy path. The specification specifically promises to hold the lazy launch's call. It does not settle what to do with an **additional** request arriving after connection but before `READY`. Add a three-moment test before promising a general readiness barrier. Busy, queued and rejected are different client experiences.

**D09 decision:** `SECURITY.md` says installation checksums the manifest and exempts developer nodes from binary checksumming. `MANIFEST.md` broadly promises reinstall after edits. In `registry/element/element.go:35`, developer handling sets both checksum slots to the developer sentinel; `manifest.Verify` and `Single.HandleConnection` treat the developer state specially. Decide whether the intended author workflow permits live manifest edits or only binary rebuilds. In particular, a declaration changing on disk and **re-announcing** it into the active command map are different operations. Don't promise live updates just because ordinary verification differs.

## 10. Reserved names and real grammar boundaries

### 10.1 Four different things described as “reserved”

| Category | Examples | Where it is enforced or interpreted |
|---|---|---|
| Hub-authored wire metadata | `cast`, `capture` | `M/util_reserved.go`, request/broadcast and response paths, transport writers |
| Response structure | `ok`, `error`, `cancelled`, `code`, `what` | Parser validation, response construction and endpoint logic |
| Contextual tokens | `timeout`, `READY`, `?`, `//`, `\|`, `<<`, `>>` | Distinct pipe, connection, hint, raw and stream states |
| Declaration restrictions | `spore.` fields, `SPORE.` IDs, reserved subject names | Schema constraints and `manifest/util.go::ValidateReservedLanguage` |

The word reserved alone is too vague for someone writing a parser. For each token answer: *which context, which author, which position, and what happens if misplaced?*

### 10.2 Arguments and flags

`cast` and `capture` are hub metadata on applicable routes. `M/ai_reserved_fields_test.go` checks top-level matching, rejected routing and quoted text. The request path can give an identifiable caller a `ReservedLanguage` failure. Broadcasts and invalid response frames do not receive a response to a response. Stream payload text that merely contains the characters `capture=...` is data; `TestStreamResponseAssemblesPayload` includes exactly that distinction.

`timeout` is consumed for pipe stages. It is not globally forbidden as an ordinary application field by the manifest reserved-name set. This means the same field name can have special meaning only when composed. State the tradeoff explicitly for authors who design a capability with its own timeout.

`request.permission` and `permission.token` materially affect routing, but the reserved-name page does not give them the same standalone treatment as `cast` or `capture`. They are not interchangeable: one is a flag requesting the permission flow, the other a specific permission value and a declared output of the permission API. Describe scope and ownership, including the legitimate hub output, before imposing a blanket declaration ban. The current normal forwarding code explicitly removes `request.permission`; do not infer a universal redaction guarantee for every field from that one cleanup step.

The five witness flags and `spore.time` align with the event types and millisecond clock. The page uses overlapping descriptions for `spore.event` and `spore.error`. Use the distinction reflected in the event producer: lifecycle/internal event vs error diagnostic. Define whether the type flag is part of the envelope or something a node may author in the copied body.

### 10.3 Prefixes and delimiters

| Token | Current reading |
|---|---|
| `publish` | Direct `OnMessage` and synchronized rejection check a string prefix; the trim in the direct path expects a following space. Manifest checks use exact keyword or keyword plus space. |
| `witness` | Direct branch checks `witness `; synchronized classification checks a broader prefix. |
| `READY` | Special exact line in connection listener, distinct from text inside a request. |
| `?` | Recognized early as a hint; separate extraction for body and handle. |
| `watch` | Provisional; working-tree branch checks `watch `; shared parser has frame-specific rules. |
| `:` | Forbidden in node IDs, command and topic declarations; structural in delegated casts and response headers. |
| `<`, `>` | Reserved in the prose; specific stream and hint validators have angle-bracket checks. The manifest subject checks and schema patterns are narrower. |
| `//` | Only at start of a chunk payload; working output excluded from assembled result. |
| `\|` | Sequences ordinary top-level stages; raw data, quoted/nested values and stream payloads have special treatment. |

`M/mycelium.go::OnSynchronizedRequest` is narrower than the general line reader: hints, pipes as a whole, witness messages, publish lines and responses aren't supported as normal synchronized submissions. A pipe **stage** can be synchronized even though the pipeline syntax itself isn't a synchronized request. That is an internal API distinction; it needn't imply extra wire grammar.

### 10.4 Namespaces and real examples

The reference distinguishes `SPORE.*` and lowercase `spore.`. The current manifest validator rejects IDs starting with `SPORE.`; the connection handler also specially reserves the actual hub ID `dev.sporeos.SPORE`. The schema's illustrative `SPORE.filesystem` is a confusing third-party example. `SPORE.hub` and `SPORE.pipe` also occur as internal routing identities; a `capture` example for a hub-authored request error should reflect the actual responder identity rather than treating all these strings as synonyms.

The following are distinct categories: installed ID (`dev.sporeos.SPORE`), capability abbreviation (`SPORE.node.spawn`), synthetic actor (`SPORE.pipe`), module (`Mycelium`) and reserved argument (`spore.time`).

## 11. Errors and their audience

### 11.1 The same word “error” covers four channels

1. **Handshake failure:** `FAIL` plus optional reason, no request handle.
2. **Operation failure:** keyed response with `error`, `code` and `what`. A hub or endpoint can author it.
3. **Diagnostic event:** an observable error such as a rejected publication or late frame. No ordinary reply is necessarily possible.
4. **Client-local failure:** a send failure, deadline or parse issue distinct from a received remote error.

`event/message/response_event.go::ResponseError` builds a response whose origin is `dev.sporeos.SPORE` and escapes the human-readable description. The response writer appends `capture` on delivery. `TestResponseErrorQuotesDescription` verifies the resulting `what` value. Never build UI behavior by parsing `what` text.

### 11.2 Compare the two vocabularies

`spec/ERRORS.md` vs `utilities/error/types.go`, comparing literal names:

| Category | Result |
|---|---|
| Codes listed in both | `Generic`, `ConnectionFailure`, `HandshakeDenial`, `InitializationFailure`, `Malformed`, `Missing`, `NotApplicable`, `NotImplemented`, `NotPermitted`, `Timeout`, `UserDenial`, `HandleInUse`, `ReservedLanguage` |
| Additional Go code constants | `OK`, `Collision`, `Empty`, `NoMatches`, `NotReady`, `RuntimeFailure` |
| Name mentioned in prose but absent from both tables | `RouteNotAllowed` |
| Modules listed in both | `Bus`, `Hub`, `Hyphae`, `Manifest`, `Message`, `Node`, `Permission`, `Policy`, `Registry`, `Spore` |
| Additional Go module constants | `Event`, `Mycelium`, `NodePool`, `Parser`, `Persistence`, `Pipe` |

`OK` as a code constant is not the success flag `ok`. But `Collision.Pipe`, `Timeout.Pipe`, `NotPermitted.Mycelium` and `Missing.NodePool` are observable in the routing tests. The errors document itself references `Timeout.Pipe` without listing `Pipe` in its module table.

### 11.3 A practical error map

| Trigger | What to look for |
|---|---|
| Unresolved command | Caller-facing `Missing.Mycelium`; lookup may have a more specific witness diagnosis such as ambiguity. |
| Ordinary permission denied | `NotPermitted.Mycelium`, not necessarily an error ending in `.Permission`. |
| Direct handle occupied | Currently `Collision.Mycelium`. |
| Outer pipe handle occupied | `HandleInUse.Pipe`. |
| Pipe field duplicates an explicit input | `Collision.Pipe`, and that destination should not execute. |
| Stage timeout | `Timeout.Pipe`. |
| Node lifecycle missing an argument | `Missing.NodePool` in the relevant tested paths. |
| Invalid stream completion | Hub-authored `Malformed.Mycelium` in the covered examples. |
| Invalid broadcast publisher | Diagnostic; no response. |
| User declines a permission request | The permission API can respond `ok no`; the attempted original operation may separately receive an ordinary denial. |

`M/ai_pipe_nodepool_test.go` is especially valuable because it goes across subsystem boundaries. It confirms the pipe caller can receive the original failure module instead of always seeing a generic pipe error. A stage error and an error constructing the stage are not the same thing.

**Small consistency review:** the `respondError` closures in `permission/allowance.go::OnRequest` and `M/topics.go::OnRequest` both construct errors with `error.Persistence`. Some failures there concern malformed input or subscription state rather than persistence. Decide whether the module describes the originating subsystem, the display owner or an implementation detail. Audit those examples before promising module-specific client behavior.

## 12. Trust risk and permissions

### 12.1 The spec mixes a target policy with current mechanisms

At the top of `SECURITY.md`, trust and risk sound like a general relationship that determines eligibility. Further down the page, four risk levels are marked unimplemented and signatures are planned. The implementation is better described by a short ordered decision procedure plus separately described installation and identity checks.

| Current decision in `permission/allowance.go::Can` | How to document it |
|---|---|
| Resolved subject is protected | Require the hub identity in this gate. Comes before regular grants or system-caller handling. |
| Subject is admin | Use the confirmation operation. Do not infer ordinary grant semantics. |
| Existing capability grant | Permit without consuming an unnecessary temporary grant. |
| Caller recorded as system | Permit through that branch, subject to the earlier protected/admin checks. |
| No explicit permit, permission flag supplied | Request permission, then retry the internal authorization check if successful. |
| Explicit temporary permit | Check matching caller, capability and age; consume a qualifying one-use grant. |
| Otherwise | No ordinary authorization. |

`OnManifestAnnouncement` constructs fully qualified risk names. `TestCanUsesFullyQualifiedRiskNames` demonstrates that withdrawing a different provider with a similar local name doesn't remove the first one's protected status. `TestProtectedCallsAreLimitedToHubInternalRequests` is the right test to read before editing the protected-actor wording.

This is not a full configurable matrix for `benign`, `standard`, `personal` and `secret`. A benign declaration by itself does not demonstrate automatic access. No risk label is evidence of an OS sandbox. Guard controls a routed operation, not everything a separate process can do on its own.

### 12.2 Trust labels and what is actually evidenced

| Spec label | Observation |
|---|---|
| `system` | Used by built-in manifests and recorded by permission announcements. The ordinary install path rejects a system manifest. Keep built-in provisioning separate from ordinary installation. |
| `developer` | Has a deliberate install confirmation and special verification treatment. This is not the `system` permission branch. See D09. |
| `standard` | A declared value in the schema and Go model. Successful signature-based promotion is not established by this implementation. |
| `trusted` | Accepted as a value, but the proposed relationship between user promotion and effective access should not be inferred from enum membership. |
| `untrusted` | A distinct enum value. The documented omitted default needs normalization or revised wording. |

The most useful simplification would be to distinguish **declared execution category**, **verification result**, **user decision**, and **effective authorization**. Those are facts with different authors and lifetimes. A versioned manifest can describe what the node asks for. A user decision is local state. Verification is an observation about a particular installed artifact. The policy decision is about one particular action. Don't overload a single YAML string to describe the whole lifecycle.

### 12.3 Permission API: the approval flow is itself made of requests

`hub/spored.manifest.spore.yaml:132` describes `permission.request`, a fully qualified capability string and optional reasons. `spore/static.go::RequestPermission` submits a synchronized request acting for the original node. `permission/allowance.go::OnRequest` asks the shell confirmation endpoint using the original requester. The effective identity isn't taken from a supplied `node=` argument on the request operation.

```text
original call needs permission
    -> may this caller request permission?
    -> may this caller invoke the selected confirmation UI?
    -> did the person approve?
    -> does the resulting permit admit the original operation?
    -> only then proceed to any additional delivery policy
```

The two helper permissions are separate requirements. `TestPermissionRequestRequiresPermissionForAPI`, `TestPermissionRequestRequiresConfirmationPermission`, `TestPermissionRequestDoesNotFallBackWithoutShell` and `TestPermissionRequestWorksAcrossRoutes` are a better introduction than making a live user click through prompts.

**One-use semantics:** the existing package tests cover matching, expiry, concurrency and not consuming an unnecessary token when already authorized. Authorization consumes a permit, not eventual operation success. A later failure doesn't imply a refund. Explicitly document ordinary grants, one-time approval and an application requesting to prompt as different things. This is the key constraint on a future guard chain or automatic retry.

### 12.4 Storage and installation are separate contracts

`permission/allowance.go::load` and `save` use YAML serialization through `StateRetrieve` and `StatePersist` under the hub identity and key `permissions`. `persist/storage.go::persistFileName` constructs `<identity>.<key>.persist` under the data directory. In this path the filename is `dev.sporeos.SPORE.permissions.persist`, **not** the `permissions.yaml` named in `SECURITY.md`. The bytes may be YAML without the filename being YAML.

The installation loop in `nodepool/nodepool.go:467` asks for each requested capability. A refusal leads to revocation handling and continuation, not an unconditional installation error. The node can be installed without every requested grant. There is also separate registry acknowledgement. If documenting a store flow, show three answers independently: installed, connected, authorized for this operation.

### 12.5 Topic authorization needs a more precise sentence

Current evidence:

- `Allowance.OnManifestAnnouncement` records risk metadata for both APIs and topics.
- Subscription is submitted to a normal API such as `dev.sporeos.SPORE.topic.subscribe`.
- `M/topics.go::topicSubscribe` resolves `topic=` to the selected topic and manages the subscriber list. The inspected body doesn't demonstrate a separate `Allowance.Can` decision for that resolved resource.
- Publication ownership is checked independently in `retrieveSubs`.

Consequently, *permission to invoke the subscribe command*, *permission to subscribe to this particular resolved topic*, and *authority to publish as its owner* must not be described as one interchangeable grant. Specify the intended unit of permission and what happens on revocation while subscribed. The current wording about spending a topic-specific permit is stronger than what this route establishes.

### 12.6 What remains outside this review

The spec itself identifies signatures and keyrings as future work. The inspected checksums, user decisions and process verification are not evidence of a publisher-signature service, reciprocal hub authenticity, a license service, encryption between hubs or process sandboxing. Keep these as prospective, independently testable requirements. The local protocol should not imply assurances that depend on those future pieces.

## 13. Conformance notebook

### 13.1 What was actually run

From the hub module, using the local toolchain and cached dependencies with downloads disabled:

```bash
cd /home/mh/dev/spore-os/spored
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -timeout=60s \
  ./internal/mycelium ./internal/permission ./internal/cparser \
  ./internal/manifest ./internal/manifestloader ./internal/hub \
  ./internal/node/... ./internal/nodepool ./internal/hyphae \
  ./internal/witness ./internal/utilities/await
```

The selected packages with tests passed. `node/broadcast_node`, `node/response_node` and `node/role_node` reported no package-local tests in this run; some behavior is covered indirectly from Mycelium. No test result here depends on the hypothetical guard changes.

```bash
cd /home/mh/dev/spore-client-libs/spore_go
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -timeout=40s ./...
GOPROXY=off GOTOOLCHAIN=local go test -count=1 -tags ai_stream_test \
  -timeout 45s -run 'TestWatchCallerAndProviderFlows|TestSendingStreamLifecycle|TestOnStreamReceivesChunksBeforeResponse|TestStreamEventsAreInformational' -v .
```

Both succeeded. The second command matters: the watch caller/provider test and stream integration fixtures are build-tagged and did **not** run under the untagged command. The watch test uses a test socket peer. This is strong evidence for client serialization and callback compatibility, not end-to-end watch support by this hub. No independent native C++ test-binary run, full draft-07 validation, other-OS run or live system installation was performed for this review.

If an offline build breaks, preserve your existing Go caches. The Linux hub links the local parser archive in `../../spore-client-libs/dist` from the module layout. [Development notes](./DEVELOPMENT.md) explain when a native archive rebuild requires `-a`. A source file in a sibling repo and a previously built native archive are not guaranteed identical simply because both are present.

### 13.2 Reusable conformance scenarios

Each row below is a proposed observable fixture. “Covered” points to representative existing evidence, not necessarily exhaustive coverage. “Decide” means the correct outcome needs a product decision; do not turn an incidental current result into a normative snapshot by accident.

| ID | Scenario | Expected evidence | Starting point |
|---|---|---|---|
| C01 | Two nodes both advertise `read`; remove one. | Ambiguity before withdrawal, unique owner after. | `TestWithdrawalPreservesOtherAbbreviationCandidates` |
| C02 | Same live handle offered to an ordinary call, pipe, hint. | Original still completes once; new call gets consistent occupied-handle code. | **Decide D02**; `TestPipeRejectsInUseHandle` |
| C03 | Delegated call sends a stream, then completes. | Live destination original caller, final consumer actor or waiter. | `TestDelegatedStreamAndResponseDestinations` |
| C04 | Protected request, comparing internal and delegated use. | Existing tested permission rule, no extra authority from acting for someone. | `TestProtectedCallsAreLimitedToHubInternalRequests` |
| C05 | Multi-field response with working output. | One aggregate, working content excluded, no repeated producer field. | `TestStreamResponseAssemblesPayload` plus a focused working-output case |
| C06 | Stage emits escaped multiline and quoted pipes. | Next stage starts only after completion; shape preserved. | `TestPipeWaitsForStreamCompletion`, `TestPipeForwardsMatchingFieldsAndPreservesWireValues` |
| C07 | Stage returns `ok cancelled`. | Later stages do not run. Outer handle survives the remapping. | `TestPipeStopsOnFailureCancellationAndDuplicate` |
| C08 | Declared topic before first subscription, then after last unsubscribe. | No deliveries or replies in either case. Decide whether diagnostics should be identical. | `TestRetrieveSubsReportsMissingTopicEntry`, `TestRetrieveSubsAllowsEmptySubscriberList` |
| C09 | Subscriber reconnects; provider restarts separately. | Reconnect needs a new subscription; provider-only restart behavior explicit. | `topics.OnNodeDisconnection`, `OnManifestWithdrawal`; **decide** |
| C10 | Permission API is available, confirmation UI isn't. | Predictable denial rather than another UI silently approving. | `TestPermissionRequestRequiresConfirmationPermission` |
| C11 | Raw address carrying `cwd`, quoted text and a pipe. | Only metadata removed; pipeline text remains application data. | `TestRawRequestShapesBodyAndUsesNormalRouting` |
| C12 | Hint provider returns guidance or doesn't answer. | Local help can still complete; provider result correlated independently. | `TestDynamicHintUsesNormalProviderReply`, `TestDynamicHintForwardsTextAndFormat` |
| C13 | Permission request declined during installation. | Installation result and grant result recorded separately. | `nodepool.nodeInstall`; add a focused scenario when changing this flow |
| C14 | Node has connected but delays `READY`. | Explicit spawn succeeds at connection; triggering lazy operation waits. | `TestNodeSpawnCompletesAfterRealHandshake`, `TestLazyLaunchCompletesOnReadyAndRejectsConcurrentLaunch` |
| C15 | A document declares a watch, nested notes and omitted defaults. | Compare author schema outcome, runtime model, announcement state separately. | **Decide D05/D07** |
| C16 | Provider leaves after opening a streamed reply. | A written outcome for caller, pending state and eventual handle reuse. | **Decide D04** |
| C17 | Alarm ends itself; second watch detached by user. | Same four client frame types and one end per accepted relationship. | Client fixture exists; real hub lifecycle still required |
| C18 | Permission approved, then operation vetoed. | One authorization attempt; no target delivery; original handle receives denial. | Proposed exercise in [the Guard note](./Spore-Guard-Flight-1.md), not baseline |

### 13.3 Example cross-repository conformance case

Write it once as a sequence of observations, not just a sequence of pretty wire strings. Decide which participant owns each assertion. For example:

```text
case: pipe carries a completed field
setup: read provides path; write declares path as an input
send caller: read ~outer | write
observe source: one read, generated handle A, original caller retained
reply source: stream path in two chunks, close field
assert target: no write before terminal response
reply source: ok on A
observe target: one write, generated handle B, path contains both chunks
reply target: ok on B
observe caller: one completion on outer
```

The parser tests can own token/value expectations. Client fixtures can own serialization, readiness and callback order. Router tests can own mapping, grants, stage sequencing and absence of delivery. The composed test can use local fixtures to verify that the layers agree. Avoid requiring literal generated handle strings, fixed map ordering, exact diagnostic prose or a particular delay unless that feature is the very contract being tested.

## 14. Scope of the three layers

**Scope check, 30 December 2026.** The [v0d3 overview](../../spore-os-protocol/versions/v0d3/OVERVIEW.md) describes local-first IPC. The three layers are the author's architectural direction, not three published v0d3 conformance levels. “Outside scope” below does **not** mean “implementation defect.” This comparison uses the same checkout as sections 1–13.

| Proposed use | Evidence in the written or running local system | What this evidence does not establish |
|---|---|---|
| **1 · Application mesh** | [Handshake](../../spore-os-protocol/versions/v0d3/HANDSHAKE.md) describes an installed node connecting to a hub. The [Linux listener](../spored/internal/pal/linux.go) uses a Unix socket. [Mycelium](../spored/internal/mycelium/mycelium.go) dispatches calls and publications. | Direct peer sockets are not required for logical app-to-app calls. Neither the handshake nor a successful route describes saved user-selected connections. |
| **1 · Satellite under one hub** | Local calls can target an installed provider. The reviewed handshake describes the local end of such an interaction. | No phone enrollment, device presence, remote presentation or offline semantics follow from a local provider's `READY`. No requirement that a phone run a hub follows either. |
| **2 · Hubs under common administration** | [Command registration](../spored/internal/mycelium/commandMap.go) records node-qualified operations and local abbreviations. [Handle mapping](../spored/internal/mycelium/handleMap.go) correlates exchanges in one router. | The reviewed names have no defined cross-hub resolution, export list, peer policy or inter-hub request lifetime. A handle unique within one router is not a network-wide job ID. |
| **3 · Independently governed hubs** | [Allowance](../spored/internal/permission/allowance.go) takes a node, capability and message. [Delegation](../spored/internal/mycelium/util.go) separates a local actor from the requester. | No equivalence between an application ID and a human recipient, reciprocal invitation, independent receiving-side consent or rights to redistribute a result is specified by those checks. |

### 14.1 Which parts of configurable communication already exist?

| Question about a path | Current evidence | Boundary |
|---|---|---|
| Which node handles a short command? | `commandMap` resolves one registered candidate. No candidate and multiple candidates are separate lookup conditions. | Unique lookup is not a saved preference for this project, display or audience. |
| Which fields reach the next call? | [Pipe implementation](../spored/internal/mycelium/pipe.go) uses the next command's declared inputs (section 3). | Name matching is not an explicit mapping between two schemas or a per-recipient disclosure policy. |
| Can different interfaces invoke one action? | The CLI and Shell both participate in the local protocol. I/O has specific requester/Shell selection rules (section 7). | The I/O rule isn't general rebinding for arbitrary providers, views or recipients. |
| Does permission to call both ends describe the connection between them? | The [pipe permission fixture](../spored/internal/mycelium/ai_permission_routing_test.go) distinguishes first- and second-stage permission. | These are per-call decisions. The fixture does not assert a saved source → destination grant for particular output fields. |
| Can someone open a view after the first viewer leaves? | Stream assembly belongs to a request; current topic subscriptions, best-effort Witness, and proposed Watch have distinct lifetimes (sections 3–5 and 7). | None of these alone provides an application history, a recoverable snapshot, a retained cursor or an audience-specific view. |
| Does the word “core” imply a complete OS service inventory? | The scope above covers CLI, Shell, Witness, Log and selected hub and Hyphae interactions. | Filesystem, windowing, sound and time examples in the vision are not a tested inventory of shipped OS providers. |

**How to classify a future report:** “The documented error code differs from the observed reply” is a discrepancy. “Two apps disagree on what `current` means” needs the relevant application contract. “My phone cannot join as a satellite” is a roadmap question unless a version actually specifies that behavior. No inter-hub or satellite run is claimed in section 13.

See [the opinionated analysis](./Spore-Protocol-Design-and-Potential.md#21-what-the-three-layers-change) for possible designs and [the security note](./Spore-Security-Design-Review.md#7-permissions-across-the-three-layers) for the proposed authority boundaries.
