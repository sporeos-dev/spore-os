# Spore OS | Security design notes for the flight

**30 December 2026 · Three-layer follow-up:** [permissions across the three layers](#7-permissions-across-the-three-layers) applies the local design to satellites, commonly administered hubs and independent people. [Protocol design and potential](./Spore-Protocol-Design-and-Potential.md#does-the-approach-fit-your-goals) examines the larger strategy. Layer 1's local IPC is the implementation baseline. Satellite, network and social contracts below are proposals.

**Scope:** defensive architecture and planning across the v0d3 hub, shared parser, C and Go clients, core nodes, and Hyphae. This is a review of the promises the design should make, not an exploit assessment or certification. “Today” refers to the local checkouts in the [spec comparison](./Spore-v0d3-Spec-vs-Implementation.md). Other sections are recommendations, not claims of deployed protection.

## My verdict in one page

**The plan is coherent if you keep four questions independent.** Which application is this? What may it do through Spore? What may its process do outside Spore? Who gets to see the conversation? A signature, a permission prompt, an OS sandbox and an observability policy answer different questions. None answers all four.

My first design choice would be to publish a narrow environment assumption: a local installation under the control of one operator. [Future service hardening](./FUTURE_SERVICE_HARDENING.md) already distinguishes the current local, machine-global model from treating the daemon as a boundary on a shared machine. Keep that qualification visible in the product until the stronger deployment model is supported and tested.

| Keep | Make explicit before expanding |
|---|---|
| Permission to ask for approval is separate from permission to do the work. | Which user and which trusted UI can approve an operation, on which platform? |
| A declined optional permission needn't prevent installation. | What remains usable after refusal, and how does the user change their mind? |
| Ownership and original requester are facts the hub tracks. | What exactly is being approved after a pipe, alias or transformation resolves? |
| Verification, connection and readiness are separate lifecycle steps. | What changes invalidate prior evidence or require a fresh user decision? |
| Shared client libraries can make correct behavior the default. | Which rules must still hold for a node that uses a different client? |

**My strongest opinion:** put the data-handling policy for Witness and Log ahead of an elaborate trust score. An approval to create a private note should have an intelligible answer to “who else gets a copy?” A progress display and a permanent record are different products.

## 1. A concrete story: save a Git handoff

Imagine the one-off CLI asks the Git node for a work summary. A pipe forwards its title and body to a notebook. The shell may ask for a decision. Witness is open and the logger is running.

| Participant | Legitimate purpose | My preferred information boundary |
|---|---|---|
| CLI or Shell | Express intent and present the result. | Show the person what will happen. Do not automatically persist a private body as history. |
| Git provider | Produce a summary of the chosen repository. | It needs the selected repository, not the user's notebook credentials or unrelated note history. |
| Hub | Resolve each operation, mediate policy and deliver fields. | Use authenticated context and effective application inputs. Keep internal permission material separate from application data. |
| Optional policy checker | Decide if this delivery is allowed. | Prefer a project reference or destination category to a full note. If full content is necessary, make that disclosure an explicit design choice. |
| Notebook provider | Write the approved note and return its reference. | It needs the approved destination and note, not every prior command or the whole repository. |
| Live witness | Explain which step ran or was declined. | Prefer operation, stage, outcome, timing and limited identifiers over copies of private content. |
| Persistent log | Help later troubleshooting. | Define a smaller durable record, retention period and readership separately from the live view. |

**Review exercise:** draw one line per movement of the private body. Mark each line “necessary for the action,” “necessary only for optional diagnostics,” or “not needed.” Repeat with the person declining the write. No delivery to the notebook is only one part of the desired outcome. A refusal doesn't undo data already shared with other participants.

## 2. Identity and policy: resist the single trust ladder

Your declared/earned distinction is useful. I'd preserve more underlying facts than the UI displays:

| Fact | Who should own it? | Example |
|---|---|---|
| Declaration | Publisher | App ID, version, requested capabilities. |
| Installation evidence | Installer, OS and verification service | Which artifact was installed and which publisher, if any, was verified. |
| User choice | Local user or managed policy | Allow this app to write to my project notebook. |
| Runtime principal | Hub and platform | Which connected caller originated this operation. |
| Current scope | Policy at point of delivery | This action, target, workload and time period. |
| Process restrictions | Operating system | Which files and services a node can use independently of hub routing. |

An app can be authentic, up to date and entirely inappropriate for an unrelated action. A developer build can be useful without becoming a system component. An expired commercial license is a product entitlement question, not evidence that an artifact came from a different publisher.

**Four future plans to keep independent:** hub authenticity for the client, node/source authenticity for the installer and hub, authorization for a particular operation, and commercial entitlement. Use established OS or maintained-library facilities rather than inventing a custom security protocol. Define what the UI does when verification is unavailable offline. “Not checked,” “not valid” and “accepted under a local development policy” should not look identical.

### What to preserve in the current hub

- [Allowance](../spored/internal/permission/allowance.go) handles protected and admin categories before ordinary grants. Existing [protected routing tests](../spored/internal/mycelium/ai_hyphae_routing_test.go) distinguish a real internal operation from acting on someone else's behalf.
- [Permission routing tests](../spored/internal/mycelium/ai_permission_routing_test.go) exercise permission to ask and permission to invoke the confirmation UI. Keep both decisions attributable to the original requester.
- [Install handling](../spored/internal/nodepool/nodepool.go) treats requested grants as optional. Preserve the distinction between “installed” and “authorized to do this.”
- [Permit tests](../spored/internal/permission/ai_can_test.go) cover matching, expiry and one-use behavior. Do not silently repeat a side-effecting authorization step just because another helper wants to inspect the request.

**Guard's role:** narrow an already eligible operation. Do not turn a positive guard verdict into a grant. A preview may explain an operation without consuming permission. An approval must correspond to the effective operation, not an earlier draft. A transformation that changes what the user is authorizing needs an explicit policy decision before delivery.

## 3. The client libraries are part of the design

### Shared parser: one meaning across languages

The [native parser](../../spore-client-libs/parser/source/parser.cpp) and [hub bridge](../spored/internal/cparser/cparser.go) are shared foundations. Use them to give honest clients predictable behavior, but keep routing authority in the hub. A different client implementation should not change which principal is charged for a call or who receives a response.

**What I'd require of every new binding:** use one cross-language corpus for ordinary text, quoted multiline values, flags vs boolean arguments, nested objects, cancellations, stream working output and watch terminal events. Compare decoded meaning and message type, not just whether a line parsed. In particular, prove that a preview and the ultimate provider interpret an ordinary path or selected project in the same way.

### C client and C++ implementation: ownership is a security contract

The [C quick reference](../../spore-client-libs/spore_c/README.md) documents callbacks, setup before `READY`, parse errors and borrowed messages. [The C interface](../../spore-client-libs/spore_c/include/spore_c.h) is also a contract inherited by future wrappers.

- Mark every callback value **borrowed until return** or **owned until release** in the API reference. Give a boring copy-and-release example before an asynchronous example. A GUI will frequently need to keep values after a callback ends.
- Keep registration, cancellation, disconnect and shutdown ownership unambiguous. A completed or abandoned operation should not leave UI work without an owner.
- Make “not ready” a real state. A failed setup must not be presented as a successful readiness signal. A connected client may still need to establish its local policy and UI state.
- Separate diagnostic metadata from message bodies. A general-purpose error callback shouldn't encourage sending entire application messages to persistent diagnostics.

### Go client: ergonomic defaults are a control

[Go documentation](../../spore-client-libs/spore_go/README.md) distinguishes borrowed request, response, publish and witness callbacks from stream events and watch frames that are safe to keep. [Client.SendRequestAndWait](../../spore-client-libs/spore_go/client.go) needs an active listener and is not intended for use inside its own listener callback.

**My design vote:** make the easy API a per-operation completion with a clearly defined owner. Keep “remote refusal,” “user cancelled,” “transport failed” and “outcome unknown” distinct. A generic retry button after an indeterminate note write could create duplicate work. A refusal before delivery and a timeout after delivery need different advice even if both are presented in red.

A future Flutter, Swift, C# or JS adapter should not invent its own security semantics. It can offer language-native futures, cancellation and owned result objects. It should retain the same identity, effective arguments and completion meanings. Include cancellation and shutdown in the starter template, not just the successful first request.

## 4. Core nodes: each has a different responsibility

All four inspected core manifests declare `system`. I would treat that as a provisioning fact, **not** an explanation of why each operation is necessary. For every built-in component, document its purpose, expected capability set, retained data and behavior when optional access is unavailable.

### `spore` — short-lived command-line caller

[CLI](../../spore-core-nodes/spore/main.go) · [manifest](../../spore-core-nodes/spore/spore.manifest.spore.yaml)

The one-shot tool bridges ordinary shell use and hub interactions. Give it an explicit contract for terminal display, script-friendly output and exit status. Distinguish progress from final data and remote rejection from a local connection error. For unattended invocation, define a clear “approval required” outcome rather than implying an absent person consented. Use synthetic, non-private examples in usage help.

**Acceptance story:** a script receives one machine-readable result or a meaningful non-success outcome. Human-readable progress cannot be mistaken for the final value. Closing the tool is not described as proof that remote work was cancelled.

### `spore-shell` — persistent UI and approval surface

[Shell](../../spore-core-nodes/spore-shell/main.go) · [manifest](../../spore-core-nodes/spore-shell/spore-shell.manifest.spore.yaml)

In one window the user can type commands, request hints, see output, receive events and answer questions. Treat a hub-mediated approval as a different UI surface from ordinary provider text. Label who is asking, the resolved operation, the destination and the duration of the choice. Avoid conflating an application-supplied explanation with an independently established fact.

Hints are also disclosures: an unfinished command and working directory may be sent to a selected provider. Give users a predictable model for when help stays local, when provider help is requested and what is shared. Separate command history, displayed output and diagnostic exports. A “private session” should state which of those stores it actually affects.

**Acceptance story:** with a stream arriving while a prompt is open, the person can still tell which operation they are approving. Cancelling returns a distinct outcome; no approval is inferred from unrelated input or output.

### `spore-witness` — live diagnostic reader

[Viewer](../../spore-core-nodes/spore-witness/main.go) · [hub delivery](../spored/internal/node/witness_node/witness_node.go)

Watching is an information capability in its own right. A person debugging a build may need timing, stages and the failing component, not unrelated clipboard contents or complete private documents. Favor narrowly scoped diagnostics. Make a more detailed view deliberate, temporary and visibly active.

Apply data minimization before unnecessary copies leave the trusted component. A viewer filter controls what is displayed; it is not the same as limiting what the viewer receives. The current witness transport is best-effort. A missing event is not proof nothing happened.

**Acceptance story:** the viewer can explain a failed note handoff using synthetic labels, outcome and correlation, without displaying its body. A missing completion displays “unknown,” not a fabricated success or denial.

### `spore-log` — persistence changes the decision

[Logger](../../spore-core-nodes/spore-log/main.go) · [manifest](../../spore-core-nodes/spore-log/spore-log.manifest.spore.yaml)

The logger is a persistent witness consumer. Rotation addresses storage management. It is not a full retention, readership, export or deletion policy. Before implementing retrieval, decide which events may be stored, which fields are omitted, how long they remain, which user owns them, who may search them, and how a support bundle is produced.

**My preference:** an operational record contains a bounded timestamp, operation or stage reference, category, duration and outcome. Even node IDs, project names and timing can be sensitive. A useful default should not require unrestricted bodies. Define a separate, explicit diagnostic capture mode if one is genuinely needed. Replaying recorded observations should never automatically repeat the original operations.

**Acceptance story:** the person can inspect a sample export before sharing it, recognize gaps in recorded activity, and predict when records expire. A decision to stop live viewing does not masquerade as deletion of existing records.

### Hyphae — local user interaction and platform guarantees

[Hyphae's own platform documentation](../../spore-hyphae/README.md) describes different experiences: macOS system authentication, Linux Polkit via the user's registered agent and Windows explicit user review. These are not interchangeable assurance claims. The Linux description also notes a fixed system prompt. Do not promise to display arbitrary operation details inside a native OS prompt where the OS doesn't support it.

Use an explicit distinction between **reviewed by a person** and **authenticated by the operating system**. State the required assurance for a given action. If the deployment cannot provide that assurance, return a clear policy outcome; a UI preference should not silently change what the action requires.

## 5. A practical order for the roadmap

| Order | Decision or deliverable | Evidence I'd want before calling it complete |
|---|---|---|
| 1 | State the supported deployment model and data policy. | A one-page answer for operator, connected user, node, UI, witness and log readership. |
| 2 | Give every application boundary the same meaning of identity and result. | A shared normal-operation fixture reaches the same outcome through C, Go, CLI and Shell. |
| 3 | Separate declared capabilities, verification and local grants. | The UI can explain an installed but ungranted app, a developer build and a verified but restricted app without relying on a single trust badge. |
| 4 | Specify daemon confinement and node isolation separately. | Per-platform service plan plus an independent node permission model; lifecycle and recovery remain functional. |
| 5 | Define promotion, quarantine, removal and updates. | User can review a change in publisher, requested rights or execution category before activation. An unsuccessful update has a documented recovery path. |
| 6 | Add remote policy helpers, Internet capabilities or hub federation only with explicit identity and disclosure contracts. | An operation crossing a new boundary carries a clear principal, eligible target, scoped fields, confirmation rules, finite wait and retirement policy. |

The [service-hardening note](./FUTURE_SERVICE_HARDENING.md) is a good starting point. Keep OS-specific controls in the platform and installation work. One documentation reconciliation: the future Windows plan mentions a named-pipe ACL, whereas the current [Windows listener](../spored/internal/pal/windows.go) uses a Unix-family socket. Name the actual planned transport when specifying its OS access controls. No cross-platform deployment was tested for this note.

**For the future HTTPS and credential nodes:** let an application request a narrowly described service operation. Prefer an established credential facility that can perform or authorize that operation without making reusable secret material ordinary message payload. Data handling must include hints, prompts, events, logs, diagnostics, exports and backups, not just the request's happy path.

## 6. Twenty minutes with a notebook

Use fake data and one real feature idea. No privileged service, outside account or live credential is needed.

- [ ] **Minutes 0–5:** draw the Git-to-notes scenario. Circle every component that can observe the note, not only the one that writes it.
- [ ] **Minutes 5–10:** pick one decision and write the prompt. Label which facts are established by the hub, which are supplied by an app and which must be decided by the user.
- [ ] **Minutes 10–15:** repeat the story with a refusal, a closed UI, a model-proposed action edited by a human, and a missing completion. Write the user-facing result for each. Separate “not sent” from “not known.”
- [ ] **Minutes 15–20:** choose the weakest **product promise** in that story. Either narrow the claim or write the positive evidence you would need to offer it responsibly.

```text
The promise I want to make:
The component responsible for keeping it:
The components that must not need the private data:
What the user can see before agreeing:
What is retained afterward, where, by whom and until when:
What happens when a necessary service is unavailable:
What an automated fixture can demonstrate:
What still needs an OS-specific review:
```

My final design test: if a user declines a permission, can the application still offer a smaller useful action, such as previewing a note instead of writing it? If so, the architecture is starting to make least privilege a product feature rather than a configuration burden.

## 7. Permissions across the three layers

**I agree with “additive” if it means adding decisions, not accumulating privileges.** The right to show a timer on a laptop doesn't include showing it on a phone. Permission to show it on one phone doesn't make it available to the user's other hub. An invitation to see the timer doesn't confer the right to pause it. Let each additional decision narrow an operation or refuse it. A new action or wider audience requires its own affirmative basis.

That gives you something like the expressive power you're after without making a laptop owner reason about an entire cloud permission system. A person should be able to answer, “Who can see or change **this**, through which app, until when?” If the only explanation is a trust rank, the system hasn't answered.

### 7.1 One example through four boundaries

Use the [meetup timeline](./Spore-Protocol-Design-and-Potential.md#20-the-timeline-as-a-protocol-experiment). The organizer can see the current title, countdown, next talk, speaker notes and reasons for timing changes. The stage needs only selected public titles and remaining time. These are **target decisions**, not guarantees in the current permission engine.

| Boundary | Who decides | Smallest useful offer | What ending it means |
|---|---|---|---|
| **1 · Local application** | The local operator and policy permit a particular application action. The source defines what it can provide. | Read the current stage summary. The control app separately requests pause. | Closing one view stops its participation. It does not cancel the timer or erase the journal. |
| **1 · Satellite** | The administering hub decides which device is authorized for the selected display. The operator considers who can see the physical screen. | Show the public summary for this session. No local daemon or general desktop access on the phone is required by the design. | Remove the display and stop new deliveries. The device should indicate elapsed freshness and clear expired content where supported. An unreachable device can't confirm a clear. |
| **2 · Another hub under the same administration** | The source hub decides what may leave; the receiving hub independently decides which local consumer may use it. | A room-specific, read-only summary. Not a mirrored directory of the owner's applications. | Closing that route leaves both hubs independently usable. A returning hub needs a current decision and state, not an unconditional backlog. |
| **3 · Independent recipient** | The organizer makes an offer; the guest can decline, choose a compatible local app or leave. Each hub still applies local policy. | Accept the current public program for this event. Commenting, inviting someone else and changing the timer are separate choices. | Either side can stop future participation. Nothing promises recovery of screenshots, exports or copies already received. |

The classification is about authority, not geography. A screen in the same room may have a public audience. A remote server may belong to the same operator. A jointly used household hub can need independent consent before the rest of the network exists. A device can be familiar without being appropriate for this particular content.

### 7.2 The new decision is about the connection

Today's [allowance model](../spored/internal/permission/allowance.go) makes local decisions about a node and capability, with special handling for protected and admin operations, grants and one-use permits. The [pipe fixture](../spored/internal/mycelium/ai_permission_routing_test.go) checks the stages separately. These are useful building blocks. They don't specify a complete policy over a source, subset of its output, audience, destination and duration.

Take three separate questions:

1. **Can the organizer app read private speaker notes?** It may need them to coordinate the session.
2. **Can it present something on the stage?** Yes, that is a normal part of the job.
3. **May those speaker notes be sent to that stage?** No. Two positive answers above don't imply a positive answer here.

One defensible first design is a deliberately limited source operation: obtain the public program directly, rather than returning the full organizer record to every renderer. Keep the view's input small enough that a replacement renderer can work without the private fields. Treat any component that *does* see the full input and constructs the smaller result as part of the trusted processing path. A checkbox hiding text after delivery is a presentation preference.

**Be precise about the limit:** local IPC policy governs what participants ask the hub to do. It doesn't control everything a process can do through the OS once it possesses data. A participant with broader OS access, persistent diagnostics or its own remote service has a separate data-handling responsibility. Don't describe a routing rule as system-wide information control. The [service-hardening plan](./FUTURE_SERVICE_HARDENING.md) and an explicit per-node isolation model address different parts of that promise.

### 7.3 The minimum explanation I'd want on screen

```text
Thursday talks · stage display
Source:       organizer's public program + timer
Recipient:    Room A display, visible to attendees
Receives:     current and next titles, remaining time
Can change:   nothing
Stops:        end of this session or earlier disconnection by operator
On reconnect: request current state; no private history
If stopped:   no new updates; existing copies cannot be recalled
```

Contrast this with “Allow stage to read timeline?” The second prompt hides the difference between today's state and accumulated history. A saved route might remember Room A, but it should neither assert that today's audience is the same nor turn a one-time choice into a permanent grant.

**Do not turn every timer tick into a user prompt.** Make the scope of the relationship understandable once, enforce its limits during use, and ask again when the meaning changes. A new renderer, new audience, additional fields, a change from viewing to controlling or an extension beyond the original session are meaningful changes. A different font generally is not.

### 7.4 What follows for clients and core nodes

| Participant | Additional design responsibility | A useful observable outcome |
|---|---|---|
| Hub / local policy | Retain the distinction between the party requesting, the local component acting, the destination and the intended reader. Local `actor:caller` is not a definition of a remote person. | A stage viewer's denied control request leaves ordinary viewing available. |
| C, Go and future clients | Distinguish a local wait ending, an operation completing, a view detaching and the underlying job ending. Expose stale and unavailable state explicitly. | Closing a display does not produce a fake “timer cancelled.” An uncertain result isn't offered as a safe automatic retry. |
| Shell and trusted approval UI | Explain the effective destination and who can see the result. An ordinary app can request attention without becoming the authority that approves its own access. | The person can decline a new destination without disabling the original local workflow. |
| Witness and Log | Consider each new observer or retained copy separately. An operational receipt can often omit content. | A useful diagnostic can describe “stage unavailable” without the private note, full program or guest list. |
| OS-facing providers | Start with a narrow, meaningful action. Time remaining, one selected output cue, presenting a chosen view and saving a chosen document are different jobs. | A timer display doesn't need sound capture, desktop-wide window control or broad file access. |
| Future satellite and inter-hub participants | Describe their role visibly. Use maintained identity and transport facilities appropriate to the deployment; keep the application's authorization decision separate. | An offline display is clearly stale. An inactive relationship isn't silently restored because a connection returned. |

### 7.5 What I would require before each expansion

- **Before another local user relies on it:** define which OS user controls the hub, which components can observe content, what stays in logs, and which native actions remain outside the hub. Keep demonstrations on synthetic data within the supported deployment assumptions.
- **Before a satellite:** document device ownership and retirement, screen audience, freshness, local retention, what happens when the hub sleeps and what happens when the device is lost. Start with a display, not a general remote controller.
- **Before a second hub:** name the owner of each resource and the decisions each side retains. Define a minimal exported operation, local naming, loss of contact, bounded waiting, version disagreement and a non-destructive way to end the relationship. An operation with an unknown result stays unknown until reconciled.
- **Before a second person:** add a legible invitation, recipient choice, the ability to decline without ongoing contact, leave and block controls, and expectations for onward sharing and retained copies. Separate withdrawing an offer from deleting an artifact already delivered. Include the interests of people *described by* the data, not only the sender and receiver.

**Cloud is a separate question.** A service passing a live update, a service storing a program while the organizer is offline and a service maintaining an account directory each learn different things and need different retention and deletion rules. Document which one is actually required. The ability to contact another hub isn't a reason to introduce all three.

### 7.6 A paper exercise before implementation

Give one person the organizer's role and another the guest's. Each separately marks **yes / no / ask again / no longer know** for these events: the guest joins late; the phone changes hands; the event ends while one hub is offline; the organizer adds private notes; the guest wants to suggest an edit; the organizer withdraws the offer after a copy was saved. Compare the answers. The value is in disagreements about who can promise what, not in getting six identical boxes.

My strongest recommendation is to build the smallest local example where **the user can change one relationship without changing the rights of every participant**. That is closer to the security goal than adding more trust levels to a global ladder.
